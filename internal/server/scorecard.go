package server

import (
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/michaelmott/the_mott_advisory/internal/content"
	"github.com/michaelmott/the_mott_advisory/internal/email"
)

const (
	// scorecardPath is where the org health scorecard is served.
	scorecardPath = "/org-health-scorecard"

	// maxFormBytes is far more than a real scorecard form needs.
	maxFormBytes = 16 << 10

	// The email form sends to whatever address is typed in, so it's capped
	// per address and overall to be useless for flooding someone's inbox.
	maxEmailsPerAddress = 3
	maxEmailsPerDay     = 100

	// honeypot is a field people can't see, so only bots fill it in.
	honeypot = "leave_blank"
)

// scorecardQuestion is a question as shown on the form.
type scorecardQuestion struct {
	content.Question
	Number int
	// Name is the form field's name.
	Name string
	// Selected is the points chosen so far, or content.Unanswered.
	Selected int
	// Missing is set when the form was sent without an answer to this.
	Missing bool
}

type scorecardArea struct {
	Title     string
	Questions []scorecardQuestion
}

type scorecardData struct {
	content.Site
	Areas   []scorecardArea
	Answers []content.Answer
	// Missing are the questions left unanswered in a submitted form.
	Missing []scorecardQuestion
	JSONLD  map[string]any
}

type scorecardResultsData struct {
	content.Site
	Result content.Result
	// Questions carry the answers along in the email form.
	Questions []scorecardQuestion
	// EmailEnabled offers the email form.
	EmailEnabled bool
	Honeypot     string
	// Email is the address typed in, kept when it needs correcting.
	Email      string
	EmailError string
	EmailSent  bool
}

func questionName(i int) string { return "q" + strconv.Itoa(i+1) }

// parseAnswers reads the answer to every question from a submitted form.
// Anything missing or not on offer is content.Unanswered.
func parseAnswers(r *http.Request) (answers []int, complete bool) {
	complete = true
	for i := range content.QuestionCount() {
		points := content.Unanswered
		for _, a := range content.Answers {
			if r.PostFormValue(questionName(i)) == strconv.Itoa(a.Points) {
				points = a.Points
			}
		}
		if points == content.Unanswered {
			complete = false
		}
		answers = append(answers, points)
	}
	return answers, complete
}

// scorecardAreas pairs the questions with answers, or with none when answers
// is nil.
func scorecardAreas(answers []int) []scorecardArea {
	var areas []scorecardArea
	i := 0
	for _, a := range content.Areas {
		area := scorecardArea{Title: a.Title}
		for _, q := range a.Questions {
			sq := scorecardQuestion{Question: q, Number: i + 1, Name: questionName(i), Selected: content.Unanswered}
			if answers != nil {
				sq.Selected = answers[i]
				sq.Missing = sq.Selected == content.Unanswered
			}
			area.Questions = append(area.Questions, sq)
			i++
		}
		areas = append(areas, area)
	}
	return areas
}

// parseForm reads a size-limited form, answering the request itself if it
// can't.
func parseForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Server) handleScorecard(w http.ResponseWriter, r *http.Request) {
	s.renderScorecard(w, r, http.StatusOK, nil)
}

func (s *Server) renderScorecard(w http.ResponseWriter, r *http.Request, status int, answers []int) {
	site := s.site(r)
	site.CanonicalURL = s.cfg.SiteURL + scorecardPath
	data := scorecardData{
		Site:    site,
		Areas:   scorecardAreas(answers),
		Answers: content.Answers,
		JSONLD: breadcrumbJSONLD(
			crumb{"Home", site.SiteURL + "/"},
			crumb{"Salesforce health scorecard", site.CanonicalURL},
		),
	}
	for _, a := range data.Areas {
		for _, q := range a.Questions {
			if q.Missing {
				data.Missing = append(data.Missing, q)
			}
		}
	}
	s.render(w, status, "scorecard.html", data)
}

// redirectToScorecard handles someone opening a results address directly.
func redirectToScorecard(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, scorecardPath, http.StatusSeeOther)
}

func (s *Server) handleScorecardResults(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	answers, complete := parseAnswers(r)
	if !complete {
		s.renderScorecard(w, r, http.StatusUnprocessableEntity, answers)
		return
	}
	s.renderResults(w, r, http.StatusOK, s.resultsData(r, answers))
}

func (s *Server) resultsData(r *http.Request, answers []int) scorecardResultsData {
	site := s.site(r)
	site.CanonicalURL = ""
	data := scorecardResultsData{
		Site:         site,
		Result:       content.Score(answers),
		EmailEnabled: s.mailer != nil,
		Honeypot:     honeypot,
	}
	for _, a := range scorecardAreas(answers) {
		data.Questions = append(data.Questions, a.Questions...)
	}
	return data
}

func (s *Server) renderResults(w http.ResponseWriter, r *http.Request, status int, data scorecardResultsData) {
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	s.render(w, status, "scorecard_results.html", data)
}

// handleScorecardEmail emails a visitor their results, and tells the owner so
// they can follow up.
func (s *Server) handleScorecardEmail(w http.ResponseWriter, r *http.Request) {
	if s.mailer == nil {
		s.handleNotFound(w, r)
		return
	}
	if !parseForm(w, r) {
		return
	}
	answers, complete := parseAnswers(r)
	if !complete {
		redirectToScorecard(w, r)
		return
	}
	data := s.resultsData(r, answers)
	data.Email = strings.TrimSpace(r.PostFormValue("email"))

	if r.PostFormValue(honeypot) != "" {
		data.EmailSent = true // tell a bot nothing
		s.renderResults(w, r, http.StatusOK, data)
		return
	}
	if !validAddress(data.Email) {
		data.EmailError = "That doesn’t look like an email address. Check it and try again."
		s.renderResults(w, r, http.StatusUnprocessableEntity, data)
		return
	}
	if !s.emailLimit.allow(data.Email, time.Now()) {
		data.EmailError = "I can’t send any more emails right now. Your results are still on this page, or try again tomorrow."
		s.renderResults(w, r, http.StatusTooManyRequests, data)
		return
	}

	err := s.mailer.Send(r.Context(), email.Message{
		To:      data.Email,
		ReplyTo: s.cfg.ContactEmail,
		Subject: fmt.Sprintf("Your Salesforce health score: %d out of %d", data.Result.Points, data.Result.Max),
		Text:    resultsEmail(data),
	})
	if err != nil {
		log.Printf("scorecard results email: %v", err)
		data.EmailError = "The email didn’t go through. Your results are still on this page, and you can try again in a minute."
		s.renderResults(w, r, http.StatusInternalServerError, data)
		return
	}
	err = s.mailer.Send(r.Context(), email.Message{
		To:      s.cfg.ContactEmail,
		ReplyTo: data.Email,
		Subject: fmt.Sprintf("Scorecard: %d out of %d (%s)", data.Result.Points, data.Result.Max, data.Result.Band.Name),
		Text:    data.Email + " asked for their scorecard results. Reply to this email to follow up.\n\n" + scoreLines(data),
	})
	if err != nil {
		// The visitor has their results, so this isn't their problem.
		log.Printf("scorecard notification email: %v", err)
	}
	data.EmailSent = true
	s.renderResults(w, r, http.StatusOK, data)
}

// scoreLines lists the score and every answer as plain text.
func scoreLines(d scorecardResultsData) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Score: %d out of %d (%s)\n", d.Result.Points, d.Result.Max, d.Result.Band.Name)
	i := 0
	for _, a := range d.Result.Areas {
		fmt.Fprintf(&b, "\n%s: %d out of %d\n", a.Title, a.Points, a.Max)
		for range a.Questions {
			q := d.Questions[i]
			fmt.Fprintf(&b, "%d. %s\n   %s\n", q.Number, q.Text, answerLabel(q.Selected))
			i++
		}
	}
	return b.String()
}

func answerLabel(points int) string {
	for _, a := range content.Answers {
		if a.Points == points {
			return a.Label
		}
	}
	return ""
}

// resultsEmail is the email a visitor gets. It contains nothing they typed,
// so the form can't be used to send someone else a message.
func resultsEmail(d scorecardResultsData) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Here are your Salesforce health scorecard results.\n\n%s\n\n%s", d.Result.Band.Summary, scoreLines(d))
	if w := d.Result.Weakest; w != nil {
		fmt.Fprintf(&b, "\nWhere to look first: %s\n%s\n%s%s\n", w.Title, w.Advice, d.SiteURL, w.NextURL)
	}
	fmt.Fprintf(&b, "\nIf you’d like to talk it through, you can book a free 30-minute call:\n%s\n", d.BookingURL)
	fmt.Fprintf(&b, "\n%s\n%s\n", d.OwnerName, d.BusinessName)
	fmt.Fprintf(&b, "\nYou’re getting this because this address was entered at %s%s. You haven’t been added to a mailing list.\n", d.SiteURL, scorecardPath)
	return b.String()
}

// validAddress reports whether s is one plain email address: no display name,
// no list, and nothing a mail service could read as more than one recipient.
func validAddress(s string) bool {
	if len(s) > 254 || strings.ContainsAny(s, " \t\r\n,;:<>\"()[]\\") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	_, domain, _ := strings.Cut(s, "@")
	return strings.Contains(domain, ".")
}

// emailLimit caps results emails per address and in total over 24 hours. It
// lives in memory, so a restart resets it.
type emailLimit struct {
	mu     sync.Mutex
	start  time.Time
	total  int
	byAddr map[string]int
}

// allow counts an email to addr and reports whether it's within the limits.
func (l *emailLimit) allow(addr string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.byAddr == nil || now.Sub(l.start) >= 24*time.Hour {
		l.start, l.total, l.byAddr = now, 0, make(map[string]int)
	}
	addr = strings.ToLower(addr)
	if l.total >= maxEmailsPerDay || l.byAddr[addr] >= maxEmailsPerAddress {
		return false
	}
	l.total++
	l.byAddr[addr]++
	return true
}

func (s *Server) handlePrivacy(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "privacy.html", s.site(r))
}
