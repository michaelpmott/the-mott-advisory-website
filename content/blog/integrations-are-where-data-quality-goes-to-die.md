---
title: Integrations are where data quality goes to die
created: 2026-12-03
updated: 2026-12-03
description: Most mid-market orgs have at least one integration everyone is afraid to touch. Here's how to make it something you can rely on.
draft: true
topic: data
---

Almost every Salesforce org I review has one: an integration that everyone is a little afraid of.

It was set up years ago, maybe by a vendor or a contractor who has since moved on. It syncs data between Salesforce and the ERP, the billing system, or marketing automation. It mostly works. When it doesn't, someone spends days figuring out why, applies a fix, and hopes it holds.

Integrations are where a lot of data quality problems start, and where they're hardest to see.

## Why integrations cause so many problems

**They write data at scale.** A user makes one mistake at a time. An integration can make the same mistake on ten thousand records overnight.

**They often run with broad permissions.** Integration users frequently have admin-level access, so they can bypass [validation rules](/blog/validation-rules-are-a-contract-not-a-fence) and overwrite fields users can't touch.

**Failures are quiet.** If a sync fails, users rarely see an error. Records just stop updating, or update partially, and nobody notices until a report looks wrong.

**Nobody owns both sides.** The Salesforce team owns Salesforce. The finance systems team owns the ERP. The integration sits in between, and often nobody owns it.

**Mapping decisions were made once.** Someone decided years ago which fields map to which, how matching works, and which system wins in a conflict. The business has changed since. The mapping hasn't.

## Signs your integration needs attention

- Users regularly see values change overnight and don't know why.
- [Duplicates](/blog/duplicates-arent-a-data-problem-theyre-a-process-problem) appear after syncs.
- Someone checks the integration "every morning" by hand.
- Nobody can say which system is the source of truth for a given field.
- Errors land in an inbox nobody monitors.

## How to make an integration reliable

**1. Document what it does.**
For each integration, write down: which objects and fields it reads and writes, how often it runs, how it matches records, and which system wins when both have changed a value. This alone often reveals problems.

**2. Decide the source of truth for every field.**
For each shared field, one system owns it. The other reads it. If both systems can edit the same field, you will eventually have conflicts.

**3. Give it its own user with the right access.**
Use a dedicated integration user with only the permissions it needs. That limits damage from mistakes and makes it easy to see in field history which changes came from the integration.

**4. Make failures visible.**
Errors should go somewhere a person will act on them, not a shared mailbox. Track failed records and retry them, and alert someone when failures pass a threshold.

**5. Name an owner.**
One person is accountable for the integration's health, even if several teams are involved.

**6. Test changes on both sides.**
Changes in Salesforce can break the integration, and so can changes in the other system. Include integration testing in your release process.

## Rebuild or repair?

Sometimes an old integration is beyond saving: built on outdated tools, undocumented, and full of workarounds. In that case, a rebuild with clear design may be cheaper than continuing to patch it.

But often, documentation, ownership, and better error handling turn a fragile integration into a reliable one without starting over. It's worth knowing which case you're in before choosing.

Integrations connect your most important systems. They deserve the same care and design as anything else that touches revenue data.
