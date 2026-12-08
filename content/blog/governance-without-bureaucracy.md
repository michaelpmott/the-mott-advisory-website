---
title: "Governance without bureaucracy: a design review in 15 minutes"
created: 2026-12-03
updated: 2026-12-03
description: You don't need a committee to keep your Salesforce org healthy. A short, regular design review catches most problems before they're built.
draft: false
topic: governance
---

When I mention governance to mid-market leaders, I can often see them picture a committee. Weekly meetings, approval forms, a slow queue where every request waits for sign-off.

That's not what most companies need. Heavy governance slows everyone down, and teams eventually route around it. What works is lighter: a short design review before significant work starts.

The questions worth asking before you build are simple: does something already do this, what happens when it fails, and who owns it? This is how to turn questions like those into a habit your team will actually keep.

## What a design review is for

A design review isn't about approving or rejecting requests. It's about catching problems while they're still cheap to fix. Fifteen minutes before building can save weeks of rework afterward.

The review should answer three things:

1. **Is this the right solution?** Not just "will it work," but does it fit how the org is designed?
2. **What could it affect?** Other automation, integrations, reports, and users.
3. **Who owns it afterward?**

## Which changes need a review

Not everything. Reviewing every picklist value is the fast route to bureaucracy. A simple rule works:

| Needs a review | Doesn't |
| --- | --- |
| New automation on core objects | Adding a picklist value |
| New objects or significant new fields | Moving fields on a layout |
| Integration changes | New reports and list views |
| Changes to sharing or security | Updating email templates |
| Anything touching finance data | Small text and label changes |

Adjust the list to your org. The point is to focus attention where mistakes are expensive.

## The 15-minute agenda

**Minutes 1 to 3: The problem.**
The builder explains what the business needs, in business terms. Not "a Flow on Opportunity" but "renewals need to be created automatically when a deal closes."

**Minutes 4 to 8: The proposed design.**
How will it be built? Which object, which tool, which fields? What already exists that's related?

**Minutes 9 to 12: The risks.**
What else could this affect? What happens when it fails? Will it hold up with bulk data? Is there a simpler option?

**Minutes 13 to 15: The decision.**
Go ahead as designed, go ahead with changes, or step back and rethink. Name the owner. Write down the decision in one or two sentences.

## Who should be in the room

Keep it small: the person building the change, someone who understands the overall design of the org, and, for bigger changes, someone from the business team affected. Three people is often enough.

If nobody on your team has the full picture of how the org fits together, that's [the gap to fill first](/blog/your-salesforce-admin-isnt-your-architect). A design review without that perspective becomes a status meeting.

## Make it routine

Hold reviews at a fixed time each week, even if there's only one item. Keep a simple log of decisions. Over a few months, that log becomes one of the most useful documents your team has: a record of why things are the way they are.

## The result

Teams that run regular design reviews tend to build less, because some requests turn out not to need building. What they do build fits together better, breaks less often, and is easier to change later.

That's what good governance looks like in a mid-market company. Not a committee, just a short conversation at the right moment.
