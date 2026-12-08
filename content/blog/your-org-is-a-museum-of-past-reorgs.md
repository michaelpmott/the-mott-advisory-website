---
title: Your org is a museum of past reorgs
created: 2026-12-03
updated: 2026-12-03
description: Every sales restructure leaves something behind in Salesforce. Over time, those leftovers make the org harder to use and harder to change.
draft: true
topic: tech-debt
---

If you want to know the history of a company's sales team, don't read the org chart. Open their Salesforce setup.

You'll find record types for a product line that was discontinued. A role hierarchy with regions that were merged two years ago. A "Segment" field with values for a go-to-market strategy that lasted three quarters. Territory fields, then a second set of territory fields, then a custom object that was supposed to replace both.

Each reorg added something. None of them took anything away.

## Why reorgs leave fossils

Sales reorganizations happen fast. Leadership decides on new territories or segments, and Salesforce has to reflect the change by the start of next quarter. There's time to add the new structure. There's almost never time to retire the old one.

So the old fields stay "just in case someone needs the history." The old record types stay because some records still use them. The old roles stay because removing them might affect sharing in ways nobody wants to test the week before a quarter starts.

Nobody decides to keep them forever. They just never get removed.

## What the fossils cost you

**Confused users.** When a rep sees "Region," "Sales Region," and "Territory," they have to guess which one matters now. Many guess wrong.

**Broken reports.** Reports built during an earlier structure still run, but they filter on fields that are no longer kept up to date. Their numbers look plausible and are quietly wrong.

**Fragile sharing.** Role hierarchies and sharing rules decide who can see which records. Leftover roles and rules make that logic harder to understand, and access problems harder to fix.

**Slower future reorgs.** Every new restructure has to work around the old ones. Each reorg takes longer than the last because there's more to untangle.

## How to make the next reorg cleaner

The next time your sales structure changes, add one step to the plan: **decide what gets retired.**

1. **List what the old structure used.** Fields, picklist values, record types, roles, territories, queues, assignment rules, and reports.
2. **Decide how to keep history.** Often a single "Legacy Segment" field or a snapshot report is enough. You rarely need the whole old structure to stay live.
3. **Migrate records forward.** Move active records onto the new structure so the old one isn't needed for daily work.
4. **Deactivate before deleting.** Hide old values and fields from users first. (Here's [the full process for fields](/blog/how-to-safely-delete-a-field-nobody-admits-to-using).) Wait a cycle. If nobody misses them, remove them.
5. **Update the reports.** Find reports and dashboards that use old fields and either fix or retire them.

## Cleaning up past reorgs

If your org already has several layers of history, start with the structure your users see every day: record types, [page layouts](/blog/page-layouts-are-a-symptom), and picklist values on Opportunity and Account. Those cause the most confusion and are usually the safest to tidy up.

Sharing and roles come later and need more care, because mistakes there affect who can see what. That's work to plan, not to rush.

## Design for the next change

Sales structures will keep changing. The goal isn't to predict the next reorg. It's to design so that the next one is easy: territories and segments defined in one place, reports built on that one place, and a habit of retiring what's no longer used.

An org that handles change gracefully isn't one that never changes. It's one that cleans up after itself.
