package content

// Service is one area of work. It's listed as a card on the home page and has
// its own page at /services/<Slug>.
type Service struct {
	Slug string
	// Title and Description are the home page card.
	Title       string
	Description string
	// PageTitle and MetaDescription are for search results.
	PageTitle       string
	MetaDescription string
	// Heading and Intro open the service's page.
	Heading string
	Intro   []string
	// Signs are symptoms that tell a reader this service fits.
	Signs []string
	// Steps are how the work is done, in order.
	Steps []Item
	// Outcomes are what the client has at the end.
	Outcomes []string
	FAQ      []Item
	// Topic is the slug of the blog topic whose posts the page lists. Empty
	// lists none.
	Topic string
}

// Path is the service page's URL path.
func (s Service) Path() string { return "/services/" + s.Slug }

// ServiceBySlug returns the service with the given slug.
func ServiceBySlug(slug string) (Service, bool) {
	for _, s := range Services {
		if s.Slug == slug {
			return s, true
		}
	}
	return Service{}, false
}

// Services are in the order they're listed on the home page.
var Services = []Service{
	{
		Slug:            "salesforce-technical-debt-cleanup",
		Title:           "Technical Debt Cleanup",
		Description:     "Find and retire the unused fields, cluttered layouts, and overlapping automation that make every change slower and riskier.",
		PageTitle:       "Salesforce Technical Debt Cleanup",
		MetaDescription: "Find which Salesforce technical debt is costing you, and retire unused fields, layouts, and automation without breaking what still matters.",
		Heading:         "Salesforce technical debt cleanup, without breaking what still works.",
		Intro: []string{
			"Technical debt in Salesforce rarely comes from one bad decision. It’s years of reasonable requests: a field for one report, a layout for one team, a Flow built in a hurry before quarter close. Each made sense at the time. Together, they make every new change slower and harder to predict.",
			"You don’t need to clean up everything. You need to know which debt is costing you, and how to remove it safely.",
		},
		Signs: []string{
			"Small changes take weeks, because nobody is sure what else they’ll affect.",
			"Core objects carry hundreds of fields, and few people can say which ones matter.",
			"The same value gets updated by more than one automation.",
			"Page layouts have multiplied by team, region, and reorg.",
			"The person who built it has left, and the documentation left too.",
		},
		Steps: []Item{
			{"See what’s there", "I take stock of the fields, layouts, automation, and access on the objects your business runs on, and find out who still depends on them."},
			{"Rank it by business impact", "Not all debt is worth paying down. We start with what slows releases, distorts reports, or puts revenue processes at risk."},
			{"Retire in small, reversible steps", "Usage gets checked, data gets backed up, and fields are hidden before they’re deleted. If something was still needed, it’s easy to bring back."},
			{"Stop it from growing back", "A short design review and a few simple standards keep new requests from rebuilding the pile."},
		},
		Outcomes: []string{
			"A ranked list of the debt worth fixing, and the debt you can safely ignore",
			"A cleanup plan your team can fit around its regular work",
			"A repeatable process for retiring fields and automation",
			"Standards for what gets added next",
		},
		FAQ: []Item{
			{"Do we have to freeze new work during a cleanup?", "No. Big cleanups that stop everything tend to stall. The plan is sized to run alongside the changes your business still needs."},
			{"Would it be easier to start over with a new org?", "Occasionally, but rarely. A new org means migrating data, rebuilding integrations, and retraining users, and the old habits come along too. It’s worth knowing what’s wrong before deciding."},
			{"Who does the actual cleanup?", "Your admins, developers, or partner. I set the order, review the approach, and check the risky parts before they ship."},
		},
		Topic: "tech-debt",
	},
	{
		Slug:            "salesforce-flow-migration",
		Title:           "Flow Modernization",
		Description:     "Move off Workflow Rules and Process Builder with a migration plan that doesn’t break the processes your teams depend on.",
		PageTitle:       "Salesforce Flow Migration from Workflow Rules and Process Builder",
		MetaDescription: "Plan a Salesforce Flow migration from Workflow Rules and Process Builder that simplifies your automation and protects the processes revenue depends on.",
		Heading:         "Salesforce Flow migration that fixes the design, not just the tool.",
		Intro: []string{
			"Salesforce ended support for Workflow Rules and Process Builder at the end of 2025. In many orgs they’re still running, still updating records, and still holding up processes the business depends on. If something goes wrong now, there are no bug fixes coming.",
			"Salesforce’s Migrate to Flow tool can convert much of it, but it converts one for one. Nine overlapping automations become nine overlapping Flows. A planned migration is your best chance to fix the design as well.",
		},
		Signs: []string{
			"Workflow Rules or Process Builder processes still run on Opportunity, Account, or Case.",
			"Nobody can say exactly what happens when a record is saved.",
			"Users get duplicate emails, or fields change for no clear reason.",
			"Flows have been added on top of old automation instead of replacing it.",
			"The migration keeps getting postponed because it feels too risky to start.",
		},
		Steps: []Item{
			{"Inventory everything", "We list every active rule, process, Flow, and trigger by object: what starts it, what it does, and who owns it."},
			{"Retire before you migrate", "Automation that no longer serves a purpose gets turned off, not rebuilt."},
			{"Design the target for each object", "I define how many Flows each object needs, what each one handles, and the order they run in. Where code is the better answer, I’ll say so."},
			{"Start low-risk, then move to revenue", "Simple objects go first. Opportunity, Quote, and anything finance relies on wait until the approach is proven."},
			{"Test real scenarios and switch cleanly", "Your team tests the business cases that matter, including bulk updates. The new Flow goes on and the old rule goes off in the same release."},
		},
		Outcomes: []string{
			"A full inventory of what runs on your core objects",
			"Fewer, clearer automations, each with a description and an owner",
			"A migration sequence that keeps critical processes running",
			"Design standards so new Flows don’t recreate the old problem",
		},
		FAQ: []Item{
			{"Can’t we just use the Migrate to Flow tool?", "It’s useful for simple rules. For objects with several overlapping automations, converting them as they are carries the conflicts into Flow. The design should come first."},
			{"Will everything move to Flow?", "Not always. Some logic belongs in Apex, some in a validation rule, and some shouldn’t exist anymore. The right answer depends on what your team can maintain."},
			{"Can our admin do the migration?", "Often, yes. With a clear target design and someone reviewing the work, a capable admin can handle much of it. More complex logic may need a developer."},
		},
		Topic: "automation",
	},
	{
		Slug:            "salesforce-data-quality",
		Title:           "Data You Can Trust",
		Description:     "Resolve duplicates, harden fragile integrations, and get to reporting that sales and finance agree on.",
		PageTitle:       "Salesforce Data Quality and Reporting You Can Trust",
		MetaDescription: "Fix Salesforce data quality at the source: duplicate records, fragile integrations, and pipeline reports that sales and finance can’t agree on.",
		Heading:         "Salesforce data your leadership team can trust.",
		Intro: []string{
			"When leaders stop trusting Salesforce, they don’t usually announce it. They export the pipeline to a spreadsheet, adjust it by hand, and make decisions from there. Soon every meeting starts with a debate about whose number is right.",
			"Bad data is usually a design problem, not a discipline problem. It comes from unclear definitions, processes that create duplicates, and integrations that fail without anyone noticing. Fix those, and the reports follow.",
		},
		Signs: []string{
			"Sales and finance report different numbers for the same quarter.",
			"The forecast gets rebuilt in a spreadsheet before every board meeting.",
			"Duplicates come back a few months after every cleanup.",
			"There’s an integration everyone is afraid to touch.",
			"“The data is wrong sometimes,” and nobody can explain when or why.",
		},
		Steps: []Item{
			{"Start from the decisions", "We pick the handful of numbers leadership relies on, then trace each one back to the fields, processes, and systems that produce it."},
			{"Agree on definitions", "Sales and finance settle what counts as pipeline, as booked, and as closed, and those definitions get built into the system."},
			{"Fix the source", "That covers how leads arrive, how reps create accounts, how records are matched, and which automation overwrites what."},
			{"Harden the integrations", "Each one gets a documented mapping, an owner, and error handling that reaches a person, so failures surface before quarter end."},
		},
		Outcomes: []string{
			"Written definitions for the numbers that matter, shared by sales and finance",
			"A prioritized plan for fixing duplicates where they start",
			"A map of your integrations, their owners, and their weak points",
			"A short set of data health measures to watch over time",
		},
		FAQ: []Item{
			{"Do we need to buy a data quality tool?", "Maybe, but not first. Salesforce’s built-in matching and duplicate rules cover a lot once the process is right. If you do need a tool, you’ll know what it has to solve."},
			{"Isn’t this a user adoption problem?", "Sometimes. More often, people work around a system that asks for the wrong things at the wrong time. Better design makes good data the easy option."},
			{"Can you help if the problem is in our ERP or billing system?", "I can help with how it connects to Salesforce and which system should own each piece of data. Changes inside the other system stay with its owners."},
		},
		Topic: "data",
	},
	{
		Slug:            "salesforce-org-consolidation",
		Title:           "Org Consolidation",
		Description:     "Bring Salesforce orgs together after an acquisition while keeping your sales teams selling.",
		PageTitle:       "Salesforce Org Consolidation After an Acquisition",
		MetaDescription: "Plan a Salesforce org consolidation after an acquisition: what to decide first, what to merge, and how to keep sales teams selling throughout.",
		Heading:         "Salesforce org consolidation after an acquisition.",
		Intro: []string{
			"After an acquisition, you often inherit a second Salesforce org with its own stages, fields, automation, and definition of a customer. Leadership wants one view of the business. The sales teams need to keep closing deals in the meantime.",
			"The hard part isn’t moving the data. It’s deciding how the combined business should work, and in what order to get there. Those decisions are best made before anyone starts migrating records.",
		},
		Signs: []string{
			"Combined pipeline is assembled by hand from two or more orgs.",
			"Two teams sell to the same accounts without knowing it.",
			"Each org uses different stages, products, and territories.",
			"You’re paying to license, maintain, and integrate more than one org.",
			"There’s pressure to merge quickly, but no agreed plan.",
		},
		Steps: []Item{
			{"Decide whether to merge at all", "Sometimes one org is right. Sometimes shared reporting or a light integration gets you what you need for less. We settle that first."},
			{"Compare the orgs", "I review each org’s data model, automation, security, integrations, and installed packages, and flag where they conflict."},
			{"Design the combined org", "Leaders from both sides agree on shared stages, account ownership, and definitions. Only what the combined business needs comes across."},
			{"Sequence around the sales calendar", "Teams move in phases, away from quarter close, with rehearsed migrations and a way back if something goes wrong."},
			{"Retire the old org properly", "Historical data, integrations, and compliance needs are handled before the old org is switched off."},
		},
		Outcomes: []string{
			"A clear recommendation: merge, connect, or leave separate, and why",
			"A target design both sides have agreed to",
			"A phased migration plan with owners, risks, and rollback points",
			"Independent oversight of whoever does the migration",
		},
		FAQ: []Item{
			{"How long does a consolidation take?", "It depends on the number of users, the amount of customization, and how different the sales processes are. The review gives you a realistic timeline before you commit to one."},
			{"Which org should we keep?", "Not automatically the bigger one or the acquirer’s. The better base is the one whose design fits the combined business with the least rework."},
			{"Do you do the migration yourself?", "No. Your team or an implementation partner does the build. I set the design and the order of work, and review what’s delivered against it."},
		},
	},
}
