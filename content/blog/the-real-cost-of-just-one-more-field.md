---
title: The real cost of "just one more field"
created: 2026-12-03
updated: 2026-12-03
description: Every field looks free when it's added. The cost shows up later, in slower changes, riskier releases, and longer onboarding.
draft: false
topic: leadership
---

Adding a field to Salesforce takes about two minutes. That's the problem.

Because it's so easy, nobody stops to ask whether it's a good idea. A sales manager needs to track something for a quarter. Marketing wants a checkbox for a campaign. Finance needs a value for one report. Each request is reasonable. Each takes two minutes.

Five years later, your Opportunity object has 350 custom fields, and nobody can tell you what half of them are for.

## Fields don't cost money to create. They cost money to keep.

The cost of a field isn't paid when it's created. It's paid every day afterward, in small amounts that are easy to ignore and hard to add up.

**Every change gets slower.** Before an admin changes or removes anything, they have to find out what depends on it. With hundreds of fields, that research takes longer, and admins get more cautious. Work that should take an afternoon takes a week.

**Releases get riskier.** Fields are referenced by Flows, validation rules, reports, integrations, and code. The more fields there are, the more hidden connections exist, and the more likely a change is to break something nobody expected.

**Users get confused.** When three fields have similar names, people pick the wrong one. Data ends up spread across "Region," "Sales Region," and "Region (New)." Reports built on one miss the data in the others.

**New hires take longer to ramp.** Every extra field on a layout is something a new rep has to learn to ignore. Crowded pages make it harder to see what actually matters.

**Integrations get fragile.** External systems often map to specific fields. Unused fields with live integrations are traps: nobody uses them in Salesforce, but deleting them breaks something elsewhere.

## A rough way to see the cost

You don't need precise numbers to make this real for your leadership team. Ask your admin or developer two questions:

1. How much of your time each week goes into figuring out what a field, Flow, or rule does before you can change it?
2. How often does a release cause a problem nobody predicted?

The answers usually surprise people. Time spent on research and rework is the hidden tax of an org that only grows.

## A better intake habit

The goal isn't to stop adding fields. It's to add them on purpose, with a [quick design review](/blog/governance-without-bureaucracy) for anything significant. Before creating a new field, ask:

- **Does a field already hold this information?** Search first. Reusing a field beats creating a near-duplicate.
- **Will someone report on it?** If nobody will filter, group, or analyze it, a note or an activity might be enough.
- **Who owns it?** Name a person who can explain why it exists.
- **How long is it needed?** Fields for a temporary initiative should have a review date.
- **What's the right type?** A picklist keeps data clean. A free-text field almost never does.

Put the business reason in the field's description. One sentence is enough, and it's what lets someone safely remove it later.

## Paying down the balance

If you already have hundreds of fields, start with the cheapest wins: fields with no data, fields not on any layout, and fields nobody has updated in a year. I've written about [how to safely delete a field nobody admits to using](/blog/how-to-safely-delete-a-field-nobody-admits-to-using).

The habit matters more than the cleanup. An org where every field has a reason and an owner stays fast. An org where fields are free keeps getting slower, two minutes at a time.
