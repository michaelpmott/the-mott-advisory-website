package content

// Answer is one of the choices offered for every scorecard question.
type Answer struct {
	Points int
	Label  string
}

// Answers are in the order they're shown.
var Answers = []Answer{
	{2, "Yes"},
	{1, "Sort of"},
	{0, "No"},
}

// Unanswered marks a question the visitor hasn't answered.
const Unanswered = -1

// maxPoints is the most points one question can score.
const maxPoints = 2

// Question is one scorecard question, with a hint for answering it.
type Question struct {
	Text string
	Hint string
}

// Area is a group of related scorecard questions.
type Area struct {
	Title     string
	Questions []Question
	// Advice, NextURL, and NextLabel are shown when this is the weakest area.
	Advice    string
	NextURL   string
	NextLabel string
}

// Areas are the scorecard's questions, in order.
var Areas = []Area{
	{
		Title: "Data and reporting",
		Questions: []Question{
			{"Do sales and finance agree on the pipeline and bookings numbers?", "If they have to reconcile in a spreadsheet every month, that’s “Sort of” at best."},
			{"Is there one official report for each key number?", "Pipeline, bookings, and forecast should each have one report that everyone uses."},
			{"Can a rep find the right account without creating a duplicate?", "Ask two reps how often they see duplicate accounts or contacts."},
		},
		Advice:    "When people don’t trust the numbers, they work around them. The cause is usually unclear definitions, duplicates, or a fragile integration, not careless users.",
		NextURL:   "/services/salesforce-data-quality",
		NextLabel: "How I approach data you can trust",
	},
	{
		Title: "Change and stability",
		Questions: []Question{
			{"Can your admin make a simple change in days, not weeks?", "Adding a picklist value or a field to a layout shouldn’t need a project plan."},
			{"Do releases go out without a round of “what broke this time?”", "Occasional issues are normal. Regular surprises are not."},
			{"Is there a sandbox where changes are tested before production?", "And is it actually used?"},
		},
		Advice:    "Slow or risky changes usually mean years of fields, layouts, and automation have piled up, and nobody can be sure what a change will touch.",
		NextURL:   "/services/salesforce-technical-debt-cleanup",
		NextLabel: "How technical debt cleanup works",
	},
	{
		Title: "Ownership and knowledge",
		Questions: []Question{
			{"Can someone explain what happens when an Opportunity is saved?", "If nobody can list the automation that runs, nobody can safely change it."},
			{"Does each major automation and integration have a named owner?", "A name, not a team."},
			{"Has anything been removed from the org in the last six months?", "Fields, Flows, layouts, reports. Healthy orgs prune. Unhealthy ones only grow."},
		},
		Advice:    "If nobody can say what runs or who owns it, every change is a guess. Start with a list of the automation on your most important object.",
		NextURL:   "/services/salesforce-flow-migration",
		NextLabel: "How I sort out automation",
	},
	{
		Title: "Direction",
		Questions: []Question{
			{"Is there a written plan for where the org is going?", "Even a one-page roadmap counts."},
		},
		Advice:    "Without a written plan, the loudest request wins. Even a one-page roadmap gives your team a reason to say “not yet.”",
		NextURL:   "/#approach",
		NextLabel: "See how the roadmap works",
	},
}

// Band is what a range of scores means. Min is the lowest score in it.
type Band struct {
	Min     int
	Name    string
	Summary string
}

// Bands run from the highest scores to the lowest. The last starts at 0.
var Bands = []Band{
	{16, "Healthy", "You have good habits. Keep the governance light and protect the people who make it work."},
	{10, "Drifting", "Things work, but they’re getting harder. This is the cheapest time to act, before the problems compound."},
	{0, "At risk", "Your team is probably working around Salesforce more than with it. Expect each new project to cost more and take longer until the foundation is fixed."},
}

// QuestionCount is how many questions the scorecard asks.
func QuestionCount() int {
	n := 0
	for _, a := range Areas {
		n += len(a.Questions)
	}
	return n
}

// AreaScore is how one area did.
type AreaScore struct {
	Area
	Points int
	Max    int
}

// Result is a completed scorecard.
type Result struct {
	Points int
	Max    int
	Band   Band
	Areas  []AreaScore
	// Weakest is the area with the lowest share of its points, the earliest
	// one if there's a tie. It's nil for a perfect score.
	Weakest *AreaScore
}

// Score works out the result for one answer, in points, to every question in
// order.
func Score(answers []int) Result {
	var r Result
	i := 0
	for _, a := range Areas {
		s := AreaScore{Area: a, Max: len(a.Questions) * maxPoints}
		for range a.Questions {
			s.Points += answers[i]
			i++
		}
		r.Points += s.Points
		r.Max += s.Max
		r.Areas = append(r.Areas, s)
	}
	for j := range r.Areas {
		s := &r.Areas[j]
		if s.Points == s.Max {
			continue
		}
		// Compares Points/Max as fractions without dividing.
		if r.Weakest == nil || s.Points*r.Weakest.Max < r.Weakest.Points*s.Max {
			r.Weakest = s
		}
	}
	for _, b := range Bands {
		if r.Points >= b.Min {
			r.Band = b
			break
		}
	}
	return r
}
