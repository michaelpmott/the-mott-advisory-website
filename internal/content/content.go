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
}

// Site is the data every page's layout needs.
type Site struct {
	BusinessName string
	Tagline      string
	BookingURL   string
	Year         int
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
	Services []Item
	Phases   []Phase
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
			{"Your team stays in the driver’s seat", "Your admins, developers, or SI partner keep doing the build. I set direction, review designs, and keep the work in the right order."},
		},
		Services: []Item{
			{"Technical Debt Cleanup", "Find and retire the unused fields, cluttered layouts, and overlapping automation that make every change slower and riskier."},
			{"Flow Modernization", "Move off Workflow Rules and Process Builder with a migration plan that doesn’t break the processes your teams depend on."},
			{"Data You Can Trust", "Resolve duplicates, harden fragile integrations, and get to reporting that sales and finance agree on."},
			{"Org Consolidation", "Bring Salesforce orgs together after an acquisition while keeping your sales teams selling."},
		},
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
			},
		},
	}
}
