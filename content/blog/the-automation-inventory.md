---
title: "The automation inventory: you can't fix what you can't see"
created: 2026-12-03
updated: 2026-12-03
description: Before you clean up, migrate, or add anything new, build a simple list of what runs when a record is saved. Here's how.
draft: false
topic: automation
---

If I could recommend one thing every Salesforce team should have, it wouldn't be a tool or a framework. It would be a list.

Specifically, a list of every piece of automation that runs on your core objects: what triggers it, what it does, and who owns it.

It sounds basic. Very few orgs have one. And without it, every change to your automation is a guess.

## Why the inventory matters

**Debugging gets faster.** When data looks wrong, the first question is "what changed this field?" An inventory turns that from an hour of digging into a quick lookup.

**Changes get safer.** Before adding a new Flow, you can see what already runs on that object and avoid overlap or conflicts.

**Migrations get possible.** [Moving off Workflow Rules and Process Builder](/services/salesforce-flow-migration), restructuring Flows, or preparing for AI features all start with knowing what you have.

**Knowledge stops living in one person's head.** When your admin leaves, the inventory stays.

## What to include

Keep it simple enough that it actually gets maintained. For each automation, capture:

| Column | Example |
| --- | --- |
| Object | Opportunity |
| Type | Record-triggered Flow (after save) |
| Name | Opp - Create Renewal on Close |
| When it runs | Stage changes to Closed Won |
| What it does | Creates a renewal Opportunity dated one year out |
| Owner | J. Rivera, Sales Ops |
| Status | Active |
| Notes | Depends on Contract End Date being set |

A spreadsheet is fine. So is a page in your team's wiki. The format matters much less than keeping it current.

## Where to look

Automation in Salesforce lives in more places than people expect. Check:

- **Record-triggered Flows**, including before-save, after-save, and scheduled paths.
- **Workflow Rules and Process Builder**, which may still be active even though they're out of support.
- **Apex triggers** and the classes they call.
- **Validation rules**, which don't change data but do block saves.
- **Assignment and auto-response rules** for Leads and Cases.
- **Approval processes.**
- **Duplicate rules and matching rules.**
- **Roll-up summary fields and formula fields** that recalculate on save.
- **Integrations and managed packages** that update records through the API or their own triggers.

That last category is the one most often missed. Managed packages and integrations can change records in ways that look like your own automation misbehaving.

## How to build it in a week

1. **Day 1:** Pick your three most important objects. Usually Opportunity, Account, and Lead.
2. **Days 2 and 3:** List everything from Setup for those objects. Flow Trigger Explorer is a good starting point for Flows.
3. **Day 4:** Talk to the people who built things. Fill in purpose and ownership.
4. **Day 5:** Mark anything that looks redundant, conflicting, or unowned. That's your first cleanup list.

You don't need to cover every object on day one. Three well-documented objects are more useful than thirty half-done ones.

## Keep it alive

An inventory that's out of date is almost worse than none. Make updating it part of your release checklist: nothing goes to production without a line in the inventory. It takes two minutes per change and saves hours later.

The inventory isn't the goal. It's what makes every other improvement possible. Once you can see your automation, you can start [making it simpler](/blog/one-object-one-trigger-one-flow).
