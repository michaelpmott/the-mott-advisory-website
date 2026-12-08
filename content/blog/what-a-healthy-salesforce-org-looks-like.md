---
title: "What a healthy Salesforce org looks like: a one-page scorecard"
created: 2026-12-03
updated: 2026-12-03
description: Ten questions any business leader can answer, no technical background required, to see whether your Salesforce org is healthy or drifting.
draft: true
topic: leadership
---

You don't need to know how a Flow works to tell whether your Salesforce org is healthy. You need to know what to ask.

This scorecard is written for business leaders. Every question can be answered by talking to your admin, your sales ops team, or your users. Score each one honestly, and you'll know where you stand in about an hour.

## How to score it

For each question, give yourself:

- **2 points** if the answer is clearly yes
- **1 point** if it's "sort of" or "it depends who you ask"
- **0 points** if it's no, or nobody knows

## The ten questions

### Data and reporting

**1. Do sales and finance agree on the pipeline and bookings numbers?**
If they reconcile in a spreadsheet every month, score low.

**2. Is there one official report for each key number?**
Pipeline, bookings, and forecast should each have one report that everyone uses.

**3. Can a rep find the right account without creating a duplicate?**
Ask two reps how often they see duplicate accounts or contacts.

### Change and stability

**4. Can your admin make a simple change in days, not weeks?**
Adding a picklist value or a field to a layout shouldn't need a project plan.

**5. Do releases go out without a round of "what broke this time?"**
Occasional issues are normal. Regular surprises are not.

**6. Is there a sandbox where changes are tested before production?**
And is it actually used?

### Ownership and knowledge

**7. Can someone explain what happens when an Opportunity is saved?**
If nobody can [list the automation that runs](/blog/the-automation-inventory), nobody can safely change it.

**8. Does each major automation and integration have a named owner?**
A name, not a team.

**9. Has anything been removed from the org in the last six months?**
Fields, Flows, layouts, reports. Healthy orgs prune. Unhealthy ones only grow.

### Direction

**10. Is there a written plan for where the org is going?**
Even a one-page roadmap counts. If priorities are set by whoever asks loudest, score zero.

## Reading your score

**16 to 20: Healthy.** You have good habits. Keep the governance light and protect the people who make it work.

**10 to 15: Drifting.** Things work, but they're getting harder. This is the cheapest time to act, before the problems compound.

**0 to 9: At risk.** Your team is probably working around Salesforce more than with it. Expect each new project to cost more and take longer until the foundation is fixed.

## What the score doesn't tell you

The scorecard tells you *whether* there's a problem. It doesn't tell you *why*. Two orgs with the same score can have very different root causes: one may suffer from tangled automation, another from a data model that no longer fits the business.

That's why I'd treat a low score as a reason to look closer, not a reason to start fixing things at random. Cleanup without a diagnosis often moves the mess around instead of removing it.

## Use it again in six months

The most useful thing about a scorecard is running it twice. Score yourself now, make a few focused changes, and score again in six months. Movement in the right direction matters more than the number itself.

If your score lands in the bottom two bands and you're not sure where to start, a [structured architecture review](/blog/what-to-expect-from-an-architecture-review) will turn these ten questions into a prioritized plan.
