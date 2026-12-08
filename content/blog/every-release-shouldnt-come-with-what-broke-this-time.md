---
title: Every release shouldn't come with "what broke this time?"
created: 2026-12-03
updated: 2026-12-03
description: A lightweight release process for Salesforce teams that don't have a DevOps budget, but are tired of surprises after every deployment.
draft: true
topic: governance
---

In a lot of mid-market companies, Salesforce releases follow a familiar pattern. Changes are built, deployed on a Friday or a Tuesday night, and then everyone waits for the messages: a rep can't save a deal, a report is suddenly empty, an integration has stopped syncing.

The team fixes the problems, and the next release repeats the cycle.

This doesn't mean you need an expensive DevOps platform or a dedicated release manager. Most of the benefit comes from a few simple habits.

## Why releases break things

Releases break things for a short list of reasons:

- **Changes were tested alone, not together.** Each change worked in isolation, but two of them interact badly.
- **Testing used ideal data.** Everything worked for a clean test record but failed on real records with missing or odd values.
- **Hidden dependencies.** A field change broke a report, an integration, or a Flow nobody remembered was using it.
- **Sandboxes are out of date.** Changes were tested in an environment that no longer resembles production.
- **Changes went straight to production.** Small "quick fixes" made directly in production skip testing entirely.

## A lightweight release process

**1. Keep a release list.**
Every change going out is written down: what it is, why it's needed, who requested it, and which objects it touches. A shared spreadsheet works fine.

**2. Check dependencies before building.**
For any change to a field, Flow, or rule, check what else uses it. Salesforce's "Where is this used?" tool and your [automation inventory](/blog/the-automation-inventory) help here.

**3. Test in a sandbox that resembles production.**
Refresh sandboxes regularly. Even a one-person team can [keep this simple](/blog/sandbox-strategy-for-teams-with-only-one-admin). Test with realistic data, including records with missing values, old record types, and bulk updates.

**4. Test business scenarios, not just features.**
Keep a short list of critical scenarios that get tested every release: create a lead and convert it, move a deal to Closed Won, create a quote, sync to the ERP. Ten scenarios tested every time catch most problems.

**5. Have a business user sign off.**
Someone who does the work should try the change before it goes live. They'll spot problems a builder won't.

**6. Release on a predictable schedule.**
Regular releases, such as every two weeks, are easier to plan, test, and communicate than random ones. Avoid releasing right before quarter close.

**7. Have a rollback plan.**
For each change, know how you'd undo it. For Flows, that might be activating the previous version. For field changes, it might mean keeping a backup of the data.

**8. Watch closely afterward.**
For a day or two after each release, check Flow error emails, integration logs, and key reports. Tell users where to report problems.

## Stop changing production directly

This is the single most valuable rule. Changes made directly in production skip every check above. They also mean your sandboxes drift away from reality, which makes future testing less reliable.

There will always be emergencies. But a real emergency is rare. "Sales needs this field by tomorrow" usually isn't one.

## Scale up when you need to

As your team grows, you may want version control, automated deployments, and a proper DevOps tool. Those are valuable. But they're most valuable when the basic habits are already in place. A tool won't fix a process that doesn't exist.

Start with a release list, a scenario checklist, and a rule against changing production directly. Most teams see the "what broke this time?" messages drop off within a few cycles.
