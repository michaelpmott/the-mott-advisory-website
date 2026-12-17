# Blog publishing schedule

The order to publish the draft posts in, two a week. Work top to bottom and
tick each post off as it goes live.

The order matters because posts link to each other. A live post can't link to
a draft (the link would 404), and `go test ./...` fails if one does. So a post
has to go live after the posts it links to, or on the same day.

## How to publish a post

1. In the post's front matter, set `draft: false`, and set `created` and
   `updated` to the publish date.
2. Run `go test ./...`. It fails if the post links to a post that's still a
   draft.
3. Commit and deploy. Then tick the post off below and write its LinkedIn post
   with `/linkedin-post <slug>`.

## Order

🔗 marks a pair of posts that link to each other: publish both on the same day.

### Week 1

- [X] **Why your board doesn't believe your pipeline number**  
  `why-your-board-doesnt-believe-your-pipeline-number` · leadership.
- [X] **Workflow Rules and Process Builder are retired. Now what?**  
  `workflow-rules-and-process-builder-are-retired` · automation.

### Week 2

- [ ] **Sales and finance should agree on one number. Here's why they don't.**  
  `sales-and-finance-should-agree-on-one-number` · data. Needs week 1's pipeline post to be live first.
- [ ] **What to expect from a Salesforce architecture review**  
  `what-to-expect-from-an-architecture-review` · buying.

### Week 3

🔗 Publish these two together.

- [ ] **Every release shouldn't come with "what broke this time?"**  
  `every-release-shouldnt-come-with-what-broke-this-time` · governance.
- [ ] **Sandbox strategy for teams with only one admin**  
  `sandbox-strategy-for-teams-with-only-one-admin` · governance.

### Week 4

- [ ] **Questions to ask before hiring a Salesforce partner for a big project**  
  `questions-to-ask-before-hiring-a-salesforce-partner` · buying.
- [ ] **Fractional, full-time, or consultancy: choosing Salesforce leadership at your stage**  
  `fractional-full-time-or-consultancy` · buying. Needs the partner questions post above to be live first, or the same day.

### Week 5

🔗 Publish these two together.

- [ ] **Salesforce isn't slow. Your org is.**  
  `salesforce-isnt-slow-your-org-is` · leadership.
- [ ] **The 80/20 of Salesforce cleanup: where to start when everything is a mess**  
  `the-80-20-of-salesforce-cleanup` · tech-debt.

### Week 6

- [ ] **Page layouts are a symptom**  
  `page-layouts-are-a-symptom` · tech-debt.
- [ ] **Agentforce and AI won't fix a messy org. They'll scale the mess.**  
  `agentforce-and-ai-wont-fix-a-messy-org` · buying.

### Week 7

- [ ] **Your org is a museum of past reorgs**  
  `your-org-is-a-museum-of-past-reorgs` · tech-debt. Needs week 6's page layouts post to be live first.
- [ ] **When Flow is the wrong answer**  
  `when-flow-is-the-wrong-answer` · automation.

### Week 8

🔗 Publish these two together.

- [ ] **Integrations are where data quality goes to die**  
  `integrations-are-where-data-quality-goes-to-die` · data.
- [ ] **Validation rules are a contract, not a fence**  
  `validation-rules-are-a-contract-not-a-fence` · data.

### Week 9

- [ ] **What a healthy Salesforce org looks like: a one-page scorecard**  
  `what-a-healthy-salesforce-org-looks-like` · leadership. Needs week 2's architecture review post to be live first.
- [ ] **Who should be allowed to build in production?**  
  `who-should-be-allowed-to-build-in-production` · governance. Needs week 3's release post to be live first.

### Week 10

- [ ] **Why "the data is wrong sometimes" is almost always an automation problem**  
  `why-the-data-is-wrong-sometimes-is-an-automation-problem` · automation.
- [ ] Open slot for a new post, such as idea #27 (merging orgs after an acquisition).

## If you reorder

Swap weeks freely, as long as these rules still hold. The tests catch a
mistake, but only after you've made it.

**Publish on the same day (they link to each other):**
- every-release-shouldnt-come-with-what-broke-this-time + sandbox-strategy-for-teams-with-only-one-admin
- salesforce-isnt-slow-your-org-is + the-80-20-of-salesforce-cleanup
- integrations-are-where-data-quality-goes-to-die + validation-rules-are-a-contract-not-a-fence

**Publish the first before (or with) the second:**
- why-your-board-doesnt-believe-your-pipeline-number → sales-and-finance-should-agree-on-one-number
- every-release-shouldnt-come-with-what-broke-this-time → who-should-be-allowed-to-build-in-production
- page-layouts-are-a-symptom → your-org-is-a-museum-of-past-reorgs
- what-to-expect-from-an-architecture-review → what-a-healthy-salesforce-org-looks-like
- questions-to-ask-before-hiring-a-salesforce-partner → fractional-full-time-or-consultancy

When a new draft links to other drafts, add it below the posts it links to and
add its rule here.
