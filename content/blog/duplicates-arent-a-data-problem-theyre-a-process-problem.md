---
title: Duplicates aren't a data problem. They're a process problem.
created: 2026-12-08
updated: 2026-12-08
description: Merging duplicate records feels productive, but they come right back unless you fix how they get created in the first place.
draft: false
topic: data
---

Most companies treat duplicate records like weeds. Every so often, someone runs a big merge project, the org looks cleaner for a while, and then the duplicates grow back.

That cycle repeats because merging treats the symptom. Duplicates are created by processes: how leads come in, how reps create accounts, how integrations sync data. Until those processes change, cleanup is temporary.

## Where duplicates come from

**Reps can't find the existing record.**
If search is clumsy, naming is inconsistent, or the rep doesn't have access to see the existing account, they'll create a new one. From their point of view, it didn't exist.

**Leads convert into new accounts by default.**
When a lead from an existing customer is converted, the rep has to choose to attach it to the existing account. If that step is easy to skip, they'll skip it.

**Integrations create without checking.**
Marketing automation, web forms, ERP syncs, and enrichment tools often create records based on their own matching logic, which may not match yours.

**Imports skip matching.**
A trade-show list or a purchased data set gets loaded without being checked against existing records.

**Ownership rules reward it.**
If creating a new account gives a rep ownership, while finding an existing one means sharing credit, people will create new accounts. That's an incentive problem, not a data problem.

## Fix the sources first

Before your next merge project, fix the places where new duplicates come in.

**1. Turn on duplicate and matching rules.**
Salesforce's built-in rules can warn or block when a user creates a likely duplicate. Start with warnings, review the matches for a few weeks, then tighten the rules.

**2. Standardize the data that matching depends on.**
Matching works best on clean values. Standardize country and state with picklists, clean up website domains, and normalize company name suffixes like "Inc." and "LLC."

**3. Review integration matching logic.**
For each system that creates records in Salesforce, find out how it decides whether a record already exists. Align it with your rules, or route new records into a review queue instead of creating them directly.

**4. Fix lead conversion.**
Make sure reps see likely matching accounts at conversion, and train them to attach rather than create.

**5. Check your incentives.**
If ownership rules encourage new accounts, address that with sales leadership. No validation rule will beat a compensation plan.

## Then clean up what's there

Once new duplicates are under control, merging the existing ones actually sticks. A few tips:

- **Start with accounts.** Contacts and opportunities hang off accounts, so clean accounts make everything else easier.
- **Decide survivorship rules up front.** When two records disagree, which value wins? The newest? The one from the ERP? Decide before you merge, not during.
- **Watch for integrations.** Merging can change record IDs that external systems rely on. Check with integration owners first.
- **Do it in batches.** Large merges are easier to check and undo when done by segment.

## Measure it

Track the number of new duplicates created each week. When the processes are fixed, that number should drop sharply and stay down. If it creeps back up, something upstream has changed, often a new integration or import.

[Clean data](/services/salesforce-data-quality) doesn't come from one heroic cleanup. It comes from processes that don't create the mess in the first place.
