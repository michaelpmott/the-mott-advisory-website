---
title: When Flow is the wrong answer
created: 2026-12-03
updated: 2026-12-03
description: Flow is powerful, but it isn't always the right tool. Sometimes code is better. Sometimes the best automation is no automation at all.
draft: true
topic: automation
---

Salesforce Flow has become the default answer to almost every request. Need a field updated? Flow. Need a record created? Flow. Need data sent somewhere? Flow.

That's mostly good. Flow lets admins build real automation without writing code, and it's far more capable than the tools it replaced.

But "can be built in Flow" isn't the same as "should be built in Flow." Choosing the wrong tool creates problems that show up months later, usually at the worst possible time.

## When code is the better choice

**Complex logic with many branches.** A Flow with dozens of decision elements and nested loops becomes very hard to read and change. The same logic in well-structured Apex, with tests, is often easier to maintain.

**High data volumes.** Flows can handle bulk operations, but heavy processing across many related records is where you're most likely to run into platform limits. Apex gives you more control over how work is batched.

**Logic that needs real testing.** Apex requires automated tests, and good teams write meaningful ones. Flow testing has improved, but it's still harder to build a thorough suite of tests around complex Flows. If a mistake would be costly, the ability to test it properly matters.

**Integrations with error handling.** Calling external systems, handling retries, and dealing with partial failures is generally cleaner in code.

**Reusable services.** If the same logic is needed from several places, like a UI, an API, and a batch job, a single Apex service is easier to keep consistent.

## When no automation is the better choice

This is the one people forget. Sometimes the best answer to an automation request is "let's not."

**The process isn't stable yet.** Automating a process that's still changing locks in today's version and makes tomorrow's change harder. Run it manually for a quarter first.

**It happens rarely.** Automation that saves five minutes a month but takes hours to build and maintain isn't a good trade.

**It covers for a missing decision.** Requests like "automatically reassign deals when X" sometimes hide an unresolved question about who owns what. Automating around it hides the problem instead of solving it.

**A report or list view would do.** Many "notify me when" requests are better served by a saved list view or a scheduled report than by an automation that sends emails nobody reads after the first week.

## When Flow is the right choice

To be clear, Flow is the right tool for a lot of work:

- Setting and cleaning up field values on save.
- Creating simple related records.
- Guided screens that walk users through a process.
- Straightforward notifications and assignments.
- Logic your admin team needs to own and change without a developer.

That last point matters. The best tool is often the one your team can actually maintain.

## Questions to ask before building

1. How complex is this logic likely to get?
2. How much data will it process at once?
3. Who will maintain it in a year?
4. How will we test it?
5. Is the underlying process stable?
6. What happens if we don't automate this at all?

Asking these takes five minutes. Rebuilding the wrong solution takes much longer.

These are the kinds of decisions an architect should weigh in on before work starts. A [short design review](/blog/governance-without-bureaucracy) up front prevents a lot of expensive rework later.
