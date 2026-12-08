---
title: What to expect from a Salesforce architecture review
created: 2026-12-03
updated: 2026-12-03
description: A plain walkthrough of what happens in a Salesforce architecture review, what you'll get at the end, and what your team needs to put in.
draft: true
topic: buying
---

"Architecture review" can sound vague, or expensive, or both. Leaders often aren't sure what actually happens, how much of their team's time it takes, or what they'll have at the end.

Here's how I usually approach a review with a new client. The pace depends on the size of the org, how much your team can take on, and what turns up along the way. For most mid-market companies it takes one to three months. Other architects work differently, but this should give you a clear picture of what a good review involves.

## First: Listening

Before looking at configuration, I talk to people. Usually:

- **Leadership:** What decisions depend on Salesforce? What don't you trust? What's coming in the next year?
- **Sales, service, and finance users:** Where does the system slow you down? What workarounds have you built?
- **The admin and any developers:** What are you afraid to touch? Where do problems keep coming from?
- **Owners of connected systems:** How do integrations work, and where do they break?

These conversations shape everything that follows. The technical review is aimed at the problems people actually have, not a generic checklist.

**Your team's time:** About an hour each for a handful of people.

## Next: The technical review

With read access to the org, I look at the areas that matter most for your business. Typically:

- **Data model:** How objects and fields are structured, and whether they still match how the business works.
- **Automation:** What runs on core objects, how it's organized, and where it overlaps or conflicts.
- **Security and access:** Who can see and change what, and whether that matches your policies.
- **Integrations:** What connects to Salesforce, how data flows, and where it's fragile.
- **Data quality:** Duplicates, incomplete records, and how reliable key reports are.
- **Release practices:** How changes are built, tested, and deployed.

I don't change anything in production during the review. The goal is to understand, not to start fixing.

**Your team's time:** Occasional questions for your admin, usually a few short calls a week.

## Then: Findings and roadmap

The findings get turned into something you can act on. This includes:

- **A plain-language summary** for leadership: what's working, what's at risk, and what it's costing the business.
- **A prioritized list of issues**, ranked by business impact and risk, not by technical interest.
- **A roadmap**, typically broken into quick wins, foundation work, and longer-term improvements.
- **Standards and guardrails** for future work, such as naming conventions, automation patterns, and a simple [design review process](/blog/governance-without-bureaucracy).

I walk through the findings with leadership and with the Salesforce team separately, because they need different levels of detail.

**Your team's time:** A couple of working sessions to review and agree on priorities.

## Finally: Starting the work

The last part of the review is getting the first items moving. Usually that means a few quick wins that build confidence, and planning for the first piece of foundation work, such as automation cleanup on a core object or fixing a fragile integration.

From there, the work shifts to ongoing oversight: design reviews before work starts, help with prioritization, and someone accountable for the org's direction.

## What you'll have at the end

- A clear understanding of where your org stands, in business terms.
- A prioritized plan that your team, or a partner, can execute.
- Standards that keep new work from adding to the problem.
- Early wins already delivered.

## What makes it work

A review is only as useful as what happens next. The engagements that go best have a leadership sponsor who cares about the outcome, an admin who is involved from day one, and a willingness to hear honest findings.

If you're considering a review, a short discovery call is the easiest way to find out whether it's the right step for your org right now.
