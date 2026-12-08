---
title: Who should be allowed to build in production?
created: 2026-12-03
updated: 2026-12-03
description: Too many system administrators is one of the most common and most overlooked risks in mid-market Salesforce orgs. Here's how to fix it.
draft: true
topic: governance
---

Here's a quick exercise: count how many people in your Salesforce org have the System Administrator profile.

In mid-market orgs, the answer is often surprising. Besides the actual admin, there are usually sales ops analysts, a former consultant, a marketing ops lead, the person who set up Salesforce originally, and sometimes an executive who asked for "full access" once.

Each of those people can change anything: automation, security, data, integrations. Most of them never meant to take on that responsibility.

## Why admin sprawl happens

It's rarely a deliberate decision. It happens because:

- **It's the quickest fix.** Someone can't see a field or run a report. Making them an admin solves the problem in seconds.
- **Consultants need access.** A partner needs to build something, gets admin access, and the account is never deactivated.
- **Roles change.** Someone who used to manage Salesforce moves to a different role but keeps their access.
- **Nobody reviews it.** Access gets granted, but rarely taken away.

## What it puts at risk

**Accidental changes.** Someone with good intentions changes a field, deactivates a rule, or edits a Flow without knowing what depends on it. These aren't malicious. They're the most common cause of unexplained breakages.

**Data exposure.** System administrators can see and export all data. If an admin account is compromised, so is everything in your CRM.

**No accountability.** When many people can change the system, it's hard to know who changed what, or why.

**Undocumented work.** Changes made by occasional admins rarely go through any testing or release process. They're also rarely documented.

## A better model

**Keep the admin list short.**
Only the people responsible for maintaining the org should have full administrator access. For many mid-market companies, that's one to three people.

**Use permission sets for everything else.**
Salesforce permission sets and permission set groups let you grant exactly the access a person needs. A sales ops analyst may need to manage reports, edit certain records in bulk, and run imports. They don't need to edit Flows or change security settings.

**Separate "power user" from "builder."**
Plenty of people need elevated access to work with data. Far fewer need to change how the system is configured. Treat those as different roles.

**Time-box consultant access.**
Give partners access for the length of the project, using named accounts, not shared logins. Remove it when the work ends.

**Review access quarterly.**
A short review of who has admin rights and powerful permissions catches drift before it becomes a problem. Many compliance frameworks expect this anyway.

## How to reduce the list without disruption

1. **List everyone with admin access** and what they actually use it for. Ask them directly.
2. **Build permission sets** that cover the real needs you found.
3. **Assign the permission sets first**, then move people off the admin profile.
4. **Give it a few weeks.** If someone hits a wall, adjust their permission set rather than restoring admin access.
5. **Document the new model** so future access requests follow it.

## It's about protecting the business

Reducing admin access can feel like a trust issue, and people sometimes take it personally. It helps to explain the reason: this isn't about who can be trusted. It's about making sure changes to a system the whole business depends on go through a deliberate, visible process.

When only a few people can build in production, and they follow a [simple release process](/blog/every-release-shouldnt-come-with-what-broke-this-time), the org becomes much more stable, and much easier to explain when something does go wrong.
