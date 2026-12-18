package blog

// Topic groups posts by subject. Each has a call to action shown at the end
// of its posts, matched to the problem readers of that topic have.
type Topic struct {
	Slug       string
	Name       string
	CTAHeading string
	CTAText    string
	// NextURL and NextLabel link to the page on this site that fits the
	// topic, for readers who aren't ready to book.
	NextURL   string
	NextLabel string
}

// Topics are the blog's subjects, in the order they're listed on the blog.
// A post's topic front matter must be one of these slugs.
var Topics = []Topic{
	{"leadership", "Trust and leadership",
		"Want a Salesforce org the business can rely on?",
		"Book a free 30-minute call for an honest read on where your org stands, and what it would take to get there.",
		"/org-health-scorecard", "Score your org in ten questions"},
	{"tech-debt", "Technical debt",
		"Not sure where to start on cleanup?",
		"Book a free 30-minute call and get an honest read on which debt is actually costing you.",
		"/services/salesforce-technical-debt-cleanup", "How technical debt cleanup works"},
	{"automation", "Flow and automation",
		"Not sure what your automation is doing?",
		"Book a free 30-minute call to talk through your automation and where the risks are.",
		"/services/salesforce-flow-migration", "How a Flow migration works"},
	{"data", "Data you can trust",
		"Tired of arguing about whose data is right?",
		"Book a free 30-minute call to talk through where your data breaks down and how to fix it at the source.",
		"/services/salesforce-data-quality", "How I approach data you can trust"},
	{"governance", "Releases and governance",
		"Want changes to stop breaking things?",
		"Book a free 30-minute call to talk through a release and review process sized for your team.",
		"/org-health-scorecard", "Score your org in ten questions"},
	{"buying", "Choosing help",
		"Weighing your options?",
		"Book a free 30-minute call for an honest read on whether a fractional architect is the right fit.",
		"/#faq", "Read common questions"},
}

// TopicBySlug returns the topic with the given slug.
func TopicBySlug(slug string) (Topic, bool) {
	for _, t := range Topics {
		if t.Slug == slug {
			return t, true
		}
	}
	return Topic{}, false
}
