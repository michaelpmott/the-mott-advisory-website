---
title: One object, one trigger, one Flow?
created: 2026-12-03
updated: 2026-12-03
description: How to structure Salesforce automation so that saving a record stays predictable, even as the business keeps asking for more.
draft: false
topic: automation
---

Ask a room of Salesforce architects how many Flows an object should have, and you'll start an argument. Some say one. Some say as many as you need. Most say "it depends."

The real goal isn't a magic number. It's **predictability**: when someone saves a record, you should be able to say exactly what will happen, in what order, and why. A structure that delivers that is a good structure, whatever the count.

## Why structure matters

When a user saves an Opportunity, Salesforce may run validation rules, before-save Flows, Apex triggers, after-save Flows, assignment rules, and more. Each piece can change data that another piece relies on.

If those pieces were added one at a time over several years, nobody designed how they work together. That leads to:

- Two automations updating the same field with different values.
- Logic that works for one record and fails during a bulk data load.
- Errors on save that nobody can trace.
- Fear of changing anything, because nobody knows what else will be affected.

## The rules I recommend

**One Apex trigger per object.** This one is close to universal. A single trigger that hands off to well-organized handler classes gives you control over the order logic runs. Multiple triggers on the same object run in an order you can't guarantee.

**Few record-triggered Flows per object, each with a clear job.** Rather than one giant Flow or dozens of small ones, aim for a small number organized by purpose and timing:

| Flow | Purpose |
| --- | --- |
| Before-save Flow | Set and clean up fields on the record being saved |
| After-save Flow | Create or update related records, send notifications |
| Scheduled paths | Time-based follow-ups |

Within each, use clear decision elements and subflows so each business rule is easy to find.

**Set Flow trigger order.** Salesforce lets you set the order in which record-triggered Flows on the same object run. Use it. If you're relying on the default, you're relying on luck.

**Don't split logic between Flow and Apex on the same concern.** If a field is calculated in Apex, don't also update it in a Flow. Decide which tool owns each piece of logic.

**Use entry conditions.** Make Flows run only when the fields they care about actually change. This makes saves faster and makes behavior easier to reason about.

## Documentation is part of the structure

Every automation should have a description that explains the business reason, not just the mechanics. And someone should be able to produce a short list of everything that runs on save for each core object. If that list doesn't exist, I've written about [building an automation inventory](/blog/the-automation-inventory).

## What about one Flow per object?

A single "master" Flow per object sounds tidy, but it often becomes enormous and hard to change safely. One person's edit can break another team's logic, and testing becomes painful.

A small set of purpose-driven Flows, with clear ordering and descriptions, usually beats both extremes.

## Getting from here to there

If your objects already have a pile of automation, don't try to restructure everything at once. Pick the object that causes the most pain, usually Opportunity, design its target structure, and [migrate to it in one planned release](/services/salesforce-flow-migration). Then move on to the next.

The question isn't "how many Flows do we have?" It's "can we explain what happens on save?" If the answer is no, the structure needs work.
