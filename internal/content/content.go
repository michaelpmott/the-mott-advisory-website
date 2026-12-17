// Package content defines the copy rendered on the site's pages.
package content

import "time"

type Item struct {
	Title       string
	Description string
}

type Phase struct {
	Label  string
	Title  string
	Timing string
	Points []string
	// Cadence is what the client gets, or how often we meet, in a line.
	CadenceLabel string
	Cadence      string
}

// Case is an anonymized client story.
type Case struct {
	Title   string
	Problem string
	Move    string
	Outcome string
}

// Cases are shown on the home page. The section is hidden while this is
// empty. Only add real work, with nothing that identifies the client:
//
//	{
//		Title:   "Short headline naming the result",
//		Problem: "What wasn't working, and what it cost the business.",
//		Move:    "The architecture decision that changed it.",
//		Outcome: "What improved, with a number if there is one.",
//	},
var Cases = []Case{}

// Site is the data every page's layout needs.
type Site struct {
	BusinessName string
	// OwnerName is the person behind the business, named on the home and about pages
	// and as the author of every blog post.
	OwnerName  string
	Tagline    string
	BookingURL string
	Year       int
	// SiteURL is the public origin, without a trailing slash.
	SiteURL string
	// CanonicalURL is this page's absolute URL. Empty leaves out the
	// canonical and og:url tags, as on a 404 page.
	CanonicalURL string
	// ContactEmail and LinkedInURL are shown in the footer when set.
	ContactEmail string
	LinkedInURL  string
	// GTMID is the Google Tag Manager container ID. Empty means the page
	// loads no analytics.
	GTMID string
	// CSPNonce is this response's Content-Security-Policy nonce, required on
	// any inline <script>.
	CSPNonce string
}

// NewSite returns the shared layout data.
func NewSite(bookingURL, gtmID string) Site {
	return Site{
		BusinessName: "The Mott Advisory",
		OwnerName:    "Michael Mott",
		Tagline:      "Fractional Salesforce Architecture",
		BookingURL:   bookingURL,
		Year:         time.Now().Year(),
		GTMID:        gtmID,
	}
}

// PostLink is a blog post as listed outside the blog, such as on the home page.
type PostLink struct {
	Slug        string
	Title       string
	Description string
}

type Page struct {
	Site
	Symptoms []string
	Benefits []Item
	// Proof is the strip of credibility points under the benefits.
	Proof    []Item
	Services []Service
	Phases   []Phase
	Cases    []Case
	FAQ      []Item
	// RecentPosts are the newest published posts.
	RecentPosts []PostLink
}

// Home returns the landing page content.
func Home(site Site, recent []PostLink) Page {
	return Page{
		Site:        site,
		RecentPosts: recent,
		Symptoms: []string{
			"Leadership has stopped trusting the pipeline numbers.",
			"Every release comes with a round of “what broke this time?”",
			"No one can say for sure what an automation does, or whether it’s still needed.",
			"Years of quick fixes have piled up, and the person who built it has moved on.",
			"An acquisition left you with more than one org and no plan to bring them together.",
		},
		Benefits: []Item{
			{"Architect-level judgment", "Decisions about your data model, security, and automation get made by someone who has seen how they play out at scale."},
			{"Without the full-time cost", "Senior architects command $200k+ salaries. A fractional engagement gives you that expertise for the hours you actually need."},
			{"Your team stays in the driver’s seat", "Your admins, developers, or SI partner keep doing the build. I set direction and keep the work in the right order. If a partner is building, I review the SOW, check designs before they’re built, and make sure what’s delivered fits your org."},
		},
		Proof: []Item{
			{"15+ years with Salesforce", "Hands-on with data models, automation, and integrations in mid-market orgs."},
			{"A steady rhythm", "Design reviews every two weeks, and a leadership update every month."},
			{"Independent", "No build hours or licenses to sell you."},
		},
		Services: Services,
		Cases:    Cases,
		Phases: []Phase{
			{
				Label:  "Step 1",
				Title:  "Discovery & Roadmap",
				Timing: "Usually 1–3 months",
				Points: []string{
					"A thorough review of your architecture, security model, and automation",
					"A ranked list of risks, explained in terms of business impact",
					"A sequenced roadmap sized for your team, budget, and priorities",
				},
				CadenceLabel: "What you get",
				Cadence:      "A findings summary for leadership, a ranked risk list, and a roadmap with milestones.",
			},
			{
				Label:  "Step 2",
				Title:  "Ongoing Architecture Oversight",
				Timing: "Ongoing",
				Points: []string{
					"Design reviews before work starts, not after it ships",
					"Hands-on coaching that grows your admins’ skills",
					"Clear, jargon-free updates so leadership always knows where things stand",
				},
				CadenceLabel: "The rhythm",
				Cadence:      "A design review every two weeks and a monthly leadership update. Usually a few days a month.",
			},
		},
		FAQ: []Item{
			{"Is my company the right size for this?", "Situation matters more than headcount. It’s usually a good fit if you have an admin or a small Salesforce team, the business has outgrown the way the org was first built, or an acquisition left you with more than one org. If you already have an architect on staff, you probably don’t need me."},
			{"What happens on the discovery call?", "It’s free and takes 30 minutes. We talk through your current setup, your team’s capacity, and whether a roadmap makes sense. If it looks like a fit, I’ll suggest a scope for the review. If it doesn’t, I’ll tell you."},
			{"How much of our time does it take?", "During the review, about an hour each with a handful of people, plus a few short calls a week with your admin. After that, a design review every two weeks and a monthly update for leadership."},
			{"Do you replace our admin or implementation partner?", "No. They keep doing the build. I give them a clear design, a sensible order of work, and someone to check decisions with."},
			{"Can you oversee a partner we’ve already hired?", "Yes. I can review the SOW and its assumptions, check designs before they’re built, give you a second opinion on change requests, and check what’s delivered before you sign off. I don’t sell build work, so I have no stake in making the project bigger."},
		},
	}
}
