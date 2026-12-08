---
title: Sandbox strategy for teams with only one admin
created: 2026-12-03
updated: 2026-12-03
description: You don't need an enterprise release pipeline to test safely. Here's a simple sandbox setup that works for a one- or two-person Salesforce team.
draft: true
topic: governance
---

Most sandbox advice is written for large teams: separate environments for development, integration testing, user acceptance, staging, and training, with a release manager moving changes between them.

If your Salesforce team is one admin, maybe with a part-time developer or consultant, that advice is more overhead than help. But the alternative many small teams fall into, building directly in production, is far riskier than it feels.

There's a middle ground that fits a small team.

## Why small teams skip sandboxes

The reasons are understandable:

- **Time.** Building in a sandbox and then deploying feels like doing the work twice.
- **Stale data.** The sandbox hasn't been refreshed in a year, so testing in it doesn't feel meaningful.
- **Deployment friction.** Moving changes between environments with change sets can be tedious and error-prone.
- **Pressure.** Requests come in urgent, and production is right there.

Each of these is real. But they're all solvable without a big process.

## A simple setup that works

**One Developer sandbox for building.**
This is where the admin builds and experiments. It's small and quick to refresh. It doesn't need much data, just enough records to try things out. If you work with a contractor, give them their own.

**One Partial Copy or Full sandbox for testing.**
This is where changes are tested against realistic data and where business users try things before release. A Partial Copy sandbox includes a sample of production data, which is usually enough. Enterprise Edition and above typically include one, so check what your licenses already cover.

That's it. Two environments, plus production.

## The workflow

1. **Build in the Developer sandbox.**
2. **Deploy to the testing sandbox** and run your key business scenarios.
3. **Have a business user try it** in the testing sandbox.
4. **Deploy to production** on your regular release day.
5. **Refresh** the testing sandbox regularly so it stays close to production.

For small teams, change sets are fine to start with. As you grow, consider moving to a tool that tracks changes in version control. But don't let the absence of a fancy tool stop you from testing at all.

## Keep sandboxes useful

**Refresh on a schedule.** Refreshing the testing sandbox after each major release, or at least quarterly, keeps it realistic. Put it on the calendar.

**Mask sensitive data.** If your sandboxes contain real customer data, consider masking personal and financial fields. Sandboxes often have looser access than production.

**Reset integrations.** After a refresh, make sure sandbox integrations point at test systems, not production ones. A sandbox that sends real emails to customers or syncs into your live ERP is a serious problem.

**Write down the post-refresh steps.** Updating integration endpoints, deactivating scheduled jobs, adding test users. A short checklist saves time and prevents mistakes.

## What can go straight to production

Being practical matters. Some changes carry so little risk that building them in a sandbox isn't worth it:

- New reports and dashboards
- List views
- Adding picklist values (if no automation depends on them)
- Small label and help-text changes

Everything else, including automation, validation rules, new fields used by automation, and permission changes, should go through the sandbox.

## The payoff

A one-admin team with two sandboxes and a simple workflow will ship fewer surprises than a larger team that builds in production. It also protects the admin: when something goes wrong, there's a clear record of what was tested and approved.

[Safe releases](/blog/every-release-shouldnt-come-with-what-broke-this-time) aren't about team size. They're about habits, and these habits fit any team.
