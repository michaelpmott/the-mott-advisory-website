---
title: Workflow Rules and Process Builder are retired. Now what?
created: 2026-12-17
updated: 2026-12-17
description: Legacy automation is out of support, but most orgs still depend on it. Here's a migration plan that doesn't break the processes revenue relies on.
draft: false
topic: automation
---

Salesforce ended support for Workflow Rules and Process Builder at the end of 2025. In many orgs, they're still running. They still fire when records are saved, and they still update fields, send emails, and kick off other automation.

The difference is that if something goes wrong now, you're on your own. No bug fixes, no support cases, and every platform release carries a little more risk for automation that Salesforce no longer maintains.

If you haven't migrated yet, you're not alone. But it's time to treat this as a planned project rather than something for "when we get a chance."

## Why a one-click conversion isn't enough

Salesforce offers a Migrate to Flow tool that converts many Workflow Rules and some Processes directly into Flows. It's useful. It's also a trap if used without thought.

The tool converts automation one-for-one. If you had six Workflow Rules and three Processes on Opportunity, you'll end up with nine Flows on Opportunity. You've changed the technology without fixing the design. The overlap, the conflicting updates, and the unclear order of operations all come with you.

Migration is the best chance you'll get to rethink how automation on each object should work. Don't waste it on a straight copy.

## A migration plan that works

**1. Inventory everything.**
List every active Workflow Rule and Process Builder process, by object. For each one, note what triggers it and what it does. If you don't have an inventory of your current automation, [start there](/blog/the-automation-inventory).

**2. Retire what's no longer needed.**
In most orgs, a real share of legacy automation is no longer doing anything useful: sending emails nobody reads, updating fields nobody uses, supporting processes that changed years ago. Turn those off rather than migrating them.

**3. Group by object, not by rule.**
Plan the migration one object at a time. For each object, [design the target state](/blog/one-object-one-trigger-one-flow): how many Flows, what each one handles, and in what order they run. Often several old rules collapse into a single, well-organized record-triggered Flow.

**4. Start with low-risk objects.**
Get the team comfortable on objects with simple automation and fewer users. Leave Opportunity, Quote, and anything finance depends on until the approach is proven.

**5. Test against real scenarios.**
For each object, write down the business scenarios that matter: a new deal is created, a deal moves to Closed Won, an account changes owner. Test those in a sandbox with realistic data, including bulk updates, not just one record at a time.

**6. Switch over cleanly.**
Activate the new Flow and deactivate the old rule in the same release. Running both "just to be safe" is how you get duplicate emails and conflicting field updates.

**7. Watch closely for two weeks.**
Monitor Flow error emails and check key fields on newly created and updated records. Problems usually show up in the first days.

## What to watch out for

- **Time-based actions.** Workflow time triggers and scheduled actions in Process Builder have pending items queued up. Plan how those will be handled before switching.
- **Field update re-evaluation.** Old Workflow Rules could re-trigger other rules after a field update. Flows behave differently. Map these chains carefully.
- **Order of execution.** Before-save Flows, after-save Flows, and Apex triggers each run at different points. Know where each piece of logic belongs.

## The payoff

A well-run migration leaves you with fewer, clearer automations, each with a description and an owner. Saves are faster, errors are easier to trace, and the next change is easier to make.

If your org has dozens of legacy rules on critical objects, [a migration plan built around your revenue processes](/services/salesforce-flow-migration) is one of the most valuable pieces of work you can do this year.
