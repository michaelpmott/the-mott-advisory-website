package server

// legacySlugs maps blog slugs that have been renamed to their current slug.
// Search engines keep crawling an old URL after a rename, so each one gets a
// permanent redirect. Add an entry whenever a post file is renamed.
var legacySlugs = map[string]string{
	"admin-vs-architect":                      "your-salesforce-admin-isnt-your-architect",
	"ai-scales-the-mess":                      "agentforce-and-ai-wont-fix-a-messy-org",
	"automation-inventory":                    "the-automation-inventory",
	"automation-structure-per-object":         "one-object-one-trigger-one-flow",
	"cost-of-one-more-field":                  "the-real-cost-of-just-one-more-field",
	"data-is-wrong-sometimes":                 "why-the-data-is-wrong-sometimes-is-an-automation-problem",
	"delete-unused-fields":                    "how-to-safely-delete-a-field-nobody-admits-to-using",
	"duplicates-are-a-process-problem":        "duplicates-arent-a-data-problem-theyre-a-process-problem",
	"first-90-days-architecture-review":       "what-to-expect-from-an-architecture-review",
	"first-90-days-of-an-architecture-review": "what-to-expect-from-an-architecture-review",
	"fractional-fulltime-consultancy":         "fractional-full-time-or-consultancy",
	"governance-design-review":                "governance-without-bureaucracy",
	"hiring-salesforce-partner":               "questions-to-ask-before-hiring-a-salesforce-partner",
	"integration-data-quality":                "integrations-are-where-data-quality-goes-to-die",
	"museum-of-reorgs":                        "your-org-is-a-museum-of-past-reorgs",
	"pipeline-number-trust":                   "why-your-board-doesnt-believe-your-pipeline-number",
	"release-what-broke":                      "every-release-shouldnt-come-with-what-broke-this-time",
	"sales-finance-one-number":                "sales-and-finance-should-agree-on-one-number",
	"salesforce-cleanup-80-20":                "the-80-20-of-salesforce-cleanup",
	"salesforce-isnt-slow":                    "salesforce-isnt-slow-your-org-is",
	"sandbox-strategy-one-admin":              "sandbox-strategy-for-teams-with-only-one-admin",
	"validation-rules-contract":               "validation-rules-are-a-contract-not-a-fence",
	"when-flow-is-wrong":                      "when-flow-is-the-wrong-answer",
	"who-builds-in-production":                "who-should-be-allowed-to-build-in-production",
	"workflow-process-builder-migration":      "workflow-rules-and-process-builder-are-retired",
}

// movedPosts maps the slugs of posts that became pages to the page's path.
var movedPosts = map[string]string{
	"salesforce-health-scorecard":              scorecardPath,
	"what-a-healthy-salesforce-org-looks-like": scorecardPath,
}
