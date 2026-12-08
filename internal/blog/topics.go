package blog

// Topic groups posts by subject. Each has a call to action shown at the end
// of its posts, matched to the problem readers of that topic have.
type Topic struct {
	Slug       string
	Name       string
	CTAHeading string
	CTAText    string
}

// Topics are the blog's subjects, in the order they're listed on the blog.
// A post's topic front matter must be one of these slugs.
var Topics = []Topic{
	{"leadership", "Trust and leadership",
		"Want a Salesforce org the business can rely on?",
		"Book a short call for an honest read on where your org stands, and what it would take to get there."},
	{"tech-debt", "Technical debt",
		"Not sure where to start on cleanup?",
		"Book a short call and get an honest read on which debt is actually costing you."},
	{"automation", "Flow and automation",
		"Not sure what your automation is doing?",
		"Book a short call to talk through your automation and where the risks are."},
	{"data", "Data you can trust",
		"Tired of arguing about whose data is right?",
		"Book a short call to talk through where your data breaks down and how to fix it at the source."},
	{"governance", "Releases and governance",
		"Want changes to stop breaking things?",
		"Book a short call to talk through a release and review process sized for your team."},
	{"buying", "Choosing help",
		"Weighing your options?",
		"Book a short call for an honest read on whether a fractional architect is the right fit."},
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
