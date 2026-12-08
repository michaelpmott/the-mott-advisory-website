---
title: "The 80/20 of Salesforce cleanup: where to start when everything is a mess"
created: 2026-12-03
updated: 2026-12-03
description: You can't fix everything at once. Here's how to pick the small set of cleanup work that makes the biggest difference.
draft: true
topic: tech-debt
---

When an org has been neglected for a few years, the problems are everywhere: hundreds of unused fields, overlapping automation, duplicate records, reports nobody trusts, permissions nobody understands.

The natural reaction is to want a big cleanup project that fixes it all. That rarely works. Big cleanups stall because the business keeps needing new things, and the cleanup always loses.

A better approach is to find the small portion of work that removes most of the pain, and do that first.

## Start with pain, not with tidiness

The goal of cleanup isn't a tidy org. It's an org that's easier to use and safer to change. So start by asking where the pain actually is:

- **What do users complain about most?** [Slow pages](/blog/salesforce-isnt-slow-your-org-is), confusing layouts, errors on save, duplicate records.
- **What slows your admin down most?** Usually tangled automation or not knowing what depends on what.
- **What do leaders distrust?** Usually pipeline, forecast, and revenue reporting.

Write down the top five answers. That's your cleanup scope. Everything else waits.

## The usual high-value targets

In most mid-market orgs, the biggest wins come from a short list.

**1. Automation on your core objects.**
Opportunity, Account, Lead, and Contact usually carry the most automation. [Consolidating overlapping Flows and triggers](/blog/one-object-one-trigger-one-flow) here reduces errors, speeds up saves, and makes every later change safer.

**2. The Opportunity page.**
It's the page your sales team lives on. Removing unused fields, splitting cluttered layouts into clear sections, and cutting heavy components has an immediate, visible effect.

**3. Duplicate accounts and contacts.**
Duplicates damage reporting, routing, and user trust all at once. Fix the source of new duplicates first, then merge the existing ones.

**4. The official reports.**
Pick the handful of reports leadership actually uses. Make sure their definitions are documented and that they're built on fields that are kept up to date.

**5. Who can change production.**
Too many system administrators makes everything else harder to control. Reducing that list is quick and lowers risk right away.

## What can usually wait

Some cleanup feels urgent but delivers less:

- **Old reports and dashboards nobody opens.** They clutter folders but rarely cause real harm. Archive them in a batch later.
- **Unused custom objects** with no automation or users. Low risk, low reward.
- **Naming consistency.** Valuable as a standard for new work, not worth renaming hundreds of existing components.

## Make cleanup part of the normal work

The most reliable way to clean an org is to attach cleanup to work that's already happening. When someone asks for a change to the Opportunity process, include retiring the old fields and Flows it replaces. When a new integration goes in, remove the old one properly.

This "leave it better than you found it" habit doesn't need a separate budget, and it keeps the org improving even when there's no dedicated cleanup project.

## Measure what changes

Pick a few simple measures before you start: the number of automations on Opportunity, the number of fields on the main layout, the duplicate rate on Accounts, the number of admins. Check them each quarter. It's motivating to see the numbers move, and it helps you explain the value to leadership.

If you're not sure where your top five problems are, that's the first thing an architecture review answers. It's much easier to clean up when you know which 20% matters.
