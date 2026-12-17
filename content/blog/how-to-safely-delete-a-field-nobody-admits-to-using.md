---
title: How to safely delete a field nobody admits to using
created: 2026-12-03
updated: 2026-12-03
description: A practical, low-risk playbook for retiring Salesforce fields without breaking reports, automation, or integrations.
draft: false
topic: tech-debt
---

Every Salesforce org has them: fields that look unused, but nobody is confident enough to delete. So they stay. Year after year, they pile up, and every layout, report, and change gets a little harder.

The fear is reasonable. Deleting the wrong field can break an integration, stop a Flow, or wipe out data someone needed. But fear isn't a strategy. With a careful process, you can [retire unused fields safely and steadily](/services/salesforce-technical-debt-cleanup).

## Step 1: Find the candidates

Start with fields that are most likely unused:

- **Fields with little or no data.** Run a report or query to see how many records have a value. A field filled in on a tiny share of records, all of them old, is a strong candidate.
- **Fields not on any page layout.** If users can't see it, they probably aren't using it. (But check integrations and automation before assuming.)
- **Fields not updated recently.** If field history tracking is on, or if a "last modified" pattern is visible, look for fields that haven't changed in a year.
- **Near-duplicates.** "Region" and "Sales Region." "Close Reason" and "Loss Reason." One of them is probably the survivor.

Make a list. Don't delete anything yet.

## Step 2: Check what depends on it

For each candidate, use Salesforce's "Where is this used?" button on the field's setup page. It shows many references, including layouts, Flows, Apex, and validation rules. If you keep an [automation inventory](/blog/the-automation-inventory), check it too. Neither catches everything, so also check:

- **Reports and dashboards** that filter or group on the field.
- **Integrations.** Ask the owners of your middleware, marketing automation, ERP, and data warehouse whether they read or write the field.
- **Formula fields** on related objects.
- **Email templates, list views, and documents** generated from Salesforce.

If something depends on the field, decide whether to update it or keep the field.

## Step 3: Hide it first

This is the step most teams skip, and it's the one that makes deletion safe.

Before deleting, **remove the field from layouts and remove users' access to it** through field-level security. The data stays. Integrations using a system account still work. But regular users can no longer see or edit it.

Then wait. One full business cycle is a good rule, which usually means a month or a quarter. If someone needs the field, they'll ask, and you've learned something without losing anything.

## Step 4: Tell people

Send a short note to sales ops, finance, marketing ops, and anyone who owns an integration:

> We're retiring these fields on [date]. They appear unused. If you rely on any of them, tell us by [date].

Short notices with clear dates get more responses than long announcements.

## Step 5: Keep the data, then delete

If there's any chance the data matters later, export it first. A simple CSV with record IDs and field values is often enough to answer historical questions.

Then delete the field. Salesforce keeps deleted fields recoverable for a short time, which gives you a small safety net, but don't rely on it as your backup.

## Step 6: Make it a habit

A one-time cleanup helps. A regular one keeps the org healthy. Set a quarterly review: pick one object, look for unused fields, and run them through this process.

Over time, this changes the culture. People learn that fields can be removed, so they're more careful about adding them. I've written more on that in [the real cost of "just one more field"](/blog/the-real-cost-of-just-one-more-field).

## When to slow down

Be extra careful with fields used by integrations, fields on objects with heavy automation, and anything tied to finance or compliance. Those deserve a closer review, and sometimes the right answer is to leave them alone until the surrounding system is better understood.

A safe deletion process isn't about being fearless. It's about replacing fear with steps.
