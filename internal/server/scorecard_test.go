package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/michaelmott/the_mott_advisory/internal/config"
	"github.com/michaelmott/the_mott_advisory/internal/content"
	"github.com/michaelmott/the_mott_advisory/internal/email"
)

type fakeSender struct {
	sent []email.Message
	// failTo makes sends to this address fail.
	failTo string
}

func (f *fakeSender) Send(_ context.Context, m email.Message) error {
	if m.To == f.failTo {
		return errors.New("service down")
	}
	f.sent = append(f.sent, m)
	return nil
}

func scorecardSite(t *testing.T, mailer email.Sender) http.Handler {
	t.Helper()
	h, err := newHandler(config.Config{
		Env: "production", SiteURL: "https://example.com",
		ContactEmail: "owner@example.com", BookingURL: "https://cal.example/book",
	}, mailer)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// answered is a form with every question given the same answer.
func answered(points string) url.Values {
	v := url.Values{}
	for i := range content.QuestionCount() {
		v.Set(questionName(i), points)
	}
	return v
}

func post(h http.Handler, path string, form url.Values, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestScorecardPages(t *testing.T) {
	h := scorecardSite(t, nil)
	form := serve(t, h, http.MethodGet, "/org-health-scorecard")
	if form.Code != http.StatusOK || strings.Count(form.Body.String(), "<fieldset") != 10 || strings.Contains(form.Body.String(), " checked") {
		t.Errorf("scorecard form: status %d, want ten unanswered questions", form.Code)
	}
	if rec := serve(t, h, http.MethodGet, "/privacy"); rec.Code != http.StatusOK {
		t.Errorf("privacy: status %d", rec.Code)
	}
	sitemap := serve(t, h, http.MethodGet, "/sitemap.xml").Body.String()
	for _, p := range []string{"/org-health-scorecard", "/privacy"} {
		if !strings.Contains(sitemap, "<loc>https://example.com"+p+"</loc>") {
			t.Errorf("sitemap missing %s", p)
		}
	}
	for _, p := range []string{"/org-health-scorecard/results", "/org-health-scorecard/email"} {
		if rec := serve(t, h, http.MethodGet, p); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/org-health-scorecard" {
			t.Errorf("GET %s: status %d to %q", p, rec.Code, rec.Header().Get("Location"))
		}
	}
	if rec := serve(t, h, http.MethodGet, "/scorecard"); rec.Code != http.StatusNotFound {
		t.Errorf("GET /scorecard: status %d, want 404", rec.Code)
	}
	get := liveSite(t)
	for _, a := range content.Areas {
		path, _, _ := strings.Cut(a.NextURL, "#")
		if code, _ := get(path); code != http.StatusOK {
			t.Errorf("%s links to %s, which returns %d", a.Title, a.NextURL, code)
		}
	}
}

func TestScorecardResults(t *testing.T) {
	h := scorecardSite(t, nil)
	rec := post(h, "/org-health-scorecard/results", answered("1"))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "10 out of 20: Drifting") || !strings.Contains(body, "https://cal.example/book") {
		t.Errorf("status %d, want a score and a booking link", rec.Code)
	}
	if rec.Header().Get("X-Robots-Tag") == "" || strings.Contains(body, `rel="canonical"`) {
		t.Error("results shouldn't be indexed")
	}
	if strings.Contains(body, "/org-health-scorecard/email") {
		t.Error("email form should be hidden when email isn't set up")
	}
	if rec := post(h, "/org-health-scorecard/email", answered("1")); rec.Code != http.StatusNotFound {
		t.Errorf("email without a sender: status %d", rec.Code)
	}
	if body := post(h, "/org-health-scorecard/results", answered("2")).Body.String(); strings.Contains(body, "Where to look first") {
		t.Error("a perfect score has no weakest area")
	}
}

func TestScorecardIncomplete(t *testing.T) {
	h := scorecardSite(t, nil)
	form := answered("2")
	form.Del("q3")
	form.Set("q7", "99")
	rec := post(h, "/org-health-scorecard/results", form)
	body := rec.Body.String()
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status %d", rec.Code)
	}
	if strings.Count(body, " checked") != 8 {
		t.Error("the eight valid answers should be kept")
	}
	for _, want := range []string{"these 2 questions", `href="#q3"`, `href="#q7"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func emailForm(addr string) url.Values {
	v := answered("1")
	v.Set("email", addr)
	return v
}

func TestScorecardEmail(t *testing.T) {
	mailer := &fakeSender{}
	h := scorecardSite(t, mailer)
	if body := post(h, "/org-health-scorecard/results", answered("1")).Body.String(); !strings.Contains(body, `action="/org-health-scorecard/email#email-results"`) {
		t.Fatal("results should offer email")
	}
	rec := post(h, "/org-health-scorecard/email", emailForm(" you@example.org "), "Sec-Fetch-Site", "same-origin")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "on their way") {
		t.Fatalf("status %d", rec.Code)
	}
	if len(mailer.sent) != 2 {
		t.Fatalf("sent %d emails, want 2", len(mailer.sent))
	}
	visitor, owner := mailer.sent[0], mailer.sent[1]
	if visitor.To != "you@example.org" || visitor.ReplyTo != "owner@example.com" || !strings.Contains(visitor.Text, "10 out of 20") || !strings.Contains(visitor.Text, "https://example.com/services/salesforce-data-quality") {
		t.Errorf("visitor email: %+v", visitor)
	}
	if owner.To != "owner@example.com" || owner.ReplyTo != "you@example.org" || !strings.Contains(owner.Text, "you@example.org") {
		t.Errorf("owner email: %+v", owner)
	}
}

func TestScorecardEmailRefused(t *testing.T) {
	mailer := &fakeSender{}
	h := scorecardSite(t, mailer)
	for _, addr := range []string{"", "nope", "a@localhost", "a@example.org,b@example.org", "A <a@example.org>", "a@example.org\r\nBcc: b@example.org"} {
		if rec := post(h, "/org-health-scorecard/email", emailForm(addr)); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%q: status %d", addr, rec.Code)
		}
	}
	if rec := post(h, "/org-health-scorecard/email", emailForm("a@example.org"), "Sec-Fetch-Site", "cross-site"); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site: status %d", rec.Code)
	}
	bot := emailForm("a@example.org")
	bot.Set(honeypot, "x")
	if rec := post(h, "/org-health-scorecard/email", bot); rec.Code != http.StatusOK {
		t.Errorf("bot: status %d", rec.Code)
	}
	big := emailForm("a@example.org")
	big.Set("junk", strings.Repeat("x", maxFormBytes))
	if rec := post(h, "/org-health-scorecard/email", big); rec.Code != http.StatusBadRequest {
		t.Errorf("oversized: status %d", rec.Code)
	}
	if rec := post(h, "/org-health-scorecard/email", url.Values{"email": {"a@example.org"}}); rec.Code != http.StatusSeeOther {
		t.Errorf("no answers: status %d", rec.Code)
	}
	if len(mailer.sent) != 0 {
		t.Errorf("sent %d emails, want none", len(mailer.sent))
	}
}

func TestScorecardEmailFailures(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	h := scorecardSite(t, &fakeSender{failTo: "you@example.org"})
	rec := post(h, "/org-health-scorecard/email", emailForm("you@example.org"))
	if body := rec.Body.String(); rec.Code != http.StatusInternalServerError || !strings.Contains(body, "10 out of 20") || !strings.Contains(body, `value="you@example.org"`) {
		t.Errorf("failed send: status %d, want the results and address kept", rec.Code)
	}
	h = scorecardSite(t, &fakeSender{failTo: "owner@example.com"})
	if rec := post(h, "/org-health-scorecard/email", emailForm("you@example.org")); rec.Code != http.StatusOK {
		t.Errorf("failed notification: status %d, want the visitor unaffected", rec.Code)
	}
	if strings.Contains(logs.String(), "you@example.org") {
		t.Error("logs contain the visitor's address")
	}
}

func TestEmailLimit(t *testing.T) {
	now := time.Now()
	var l emailLimit
	for range maxEmailsPerAddress {
		if !l.allow("you@example.org", now) {
			t.Fatal("blocked too early")
		}
	}
	if l.allow("YOU@example.org", now) {
		t.Error("per-address limit should ignore case")
	}
	for i := range maxEmailsPerDay - maxEmailsPerAddress {
		if !l.allow(fmt.Sprintf("p%d@example.org", i), now) {
			t.Fatal("blocked before the daily limit")
		}
	}
	if l.allow("new@example.org", now) {
		t.Error("daily limit not applied")
	}
	if !l.allow("you@example.org", now.Add(24*time.Hour)) {
		t.Error("limits should reset after a day")
	}

	h := scorecardSite(t, &fakeSender{})
	var rec *httptest.ResponseRecorder
	for range maxEmailsPerAddress + 1 {
		rec = post(h, "/org-health-scorecard/email", emailForm("you@example.org"))
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("over the limit: status %d", rec.Code)
	}
}

// TestPagesLinkToScorecard checks for the link in each page's own content,
// since the footer has one on every page.
func TestPagesLinkToScorecard(t *testing.T) {
	get := liveSite(t)
	paths := []string{"/", "/about", "/blog/why-your-board-doesnt-believe-your-pipeline-number"}
	for _, svc := range content.Services {
		paths = append(paths, svc.Path())
	}
	for _, p := range paths {
		_, body := get(p)
		main, _, _ := strings.Cut(body, "</main>")
		if !strings.Contains(main, `href="/org-health-scorecard"`) {
			t.Errorf("%s doesn't link to the scorecard", p)
		}
	}
	code, body := get("/org-health-scorecard?utm_source=linkedin&utm_medium=post")
	if code != http.StatusOK || !strings.Contains(body, `<link rel="canonical" href="https://example.com/org-health-scorecard">`) {
		t.Errorf("tagged link: status %d, want the untagged canonical address", code)
	}
}

// TestBadEmailSettingKeepsSiteUp checks that a mistyped sender only turns off
// the email form.
func TestBadEmailSettingKeepsSiteUp(t *testing.T) {
	h, err := New(config.Config{Env: "production", EmailFrom: "nope", ForwardEmailToken: "x", ContactEmail: "owner@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	rec := post(h, "/org-health-scorecard/results", answered("1"))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "/org-health-scorecard/email") {
		t.Errorf("status %d, want results without the email form", rec.Code)
	}
}
