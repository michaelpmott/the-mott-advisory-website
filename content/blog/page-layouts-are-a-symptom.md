---
title: Page layouts are a symptom
created: 2026-12-03
updated: 2026-12-03
description: When an object has a dozen page layouts, the real problem usually isn't the layouts. It's how the company makes decisions about Salesforce.
draft: true
topic: tech-debt
---

I sometimes open an org and find 14 page layouts on Opportunity. One for each region, one for partners, one for renewals, one called "Sales Layout NEW," and one called "DO NOT USE."

It's tempting to treat that as a configuration problem. Consolidate the layouts, use dynamic forms, tidy up, move on.

But layouts rarely multiply on their own. They multiply because of how decisions get made. Fix the layouts without fixing the decision-making, and they'll grow back.

## What too many layouts tell you

**Every team gets its own version.** When a regional leader wants a field moved, the easiest answer is a new layout just for them. That avoids a debate in the short term, and creates a maintenance problem forever.

**Nobody owns the shared design.** If no one is responsible for how Opportunity should work across the company, each team designs its own corner. Layouts are just the most visible sign.

**Processes have drifted apart.** Sometimes different layouts reflect real differences: a renewal really does need different fields from a new deal. But often, teams are running slightly different versions of the same process because nobody brought them together.

**Old decisions never get reversed.** "Sales Layout NEW" was new once. The old one stayed because some profile still used it.

## The hidden cost

Multiple layouts make every change multiply. [Adding a field](/blog/the-real-cost-of-just-one-more-field) means adding it to 14 layouts, or forgetting a few and getting support tickets. Testing a change means checking 14 views. Training new reps means explaining which layout they'll see and why.

Worse, different layouts often lead to different data. If a required field appears on one layout but not another, reports will show gaps that look like rep behavior but are really design.

## Questions to ask before consolidating

Before cutting layouts, find out why each one exists:

1. **Who uses it?** Check which profiles and record types are assigned to it.
2. **What's different about it?** Compare it to the main layout. Often the difference is two or three fields.
3. **Is the difference about the process or about preference?** Renewals versus new business is a process difference. "Our region likes the Amount field higher up" is a preference.

Process differences may justify separate record types or sections. Preferences usually don't justify a separate layout.

## A healthier approach

- **One primary layout per real process**, not per team.
- **Dynamic Forms and visibility rules** to show fields only when they're relevant, instead of separate layouts.
- **A named owner** for each core object's design, who decides how requests from different teams get handled.
- **A simple intake rule:** a new layout needs a process reason, written down.

## The layout is the easy part

Consolidating layouts is a few days of careful work. Changing how decisions get made takes longer: it means agreeing on shared processes, giving someone the authority to say no, and accepting that not every team gets a custom version.

That second part is the real fix. When a company has clear ownership of its Salesforce design, layouts stay under control without anyone having to police them.

If your org has more layouts than anyone can explain, it's worth asking what else has multiplied the same way. Usually, it's automation, fields, and reports too.
