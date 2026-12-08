---
title: Why "the data is wrong sometimes" is almost always an automation problem
created: 2026-12-03
updated: 2026-12-03
description: Intermittent data problems feel random. They usually aren't. Here's how to trace them back to the automation that causes them.
draft: true
topic: automation
---

"The data is wrong sometimes" might be the most frustrating bug report in Salesforce. It's vague, it's hard to reproduce, and it tends to get blamed on users.

"Reps must be entering it wrong." "Someone probably edited it by hand." "It's a one-off."

Sometimes that's true. But when the same kind of wrong data keeps appearing, and it appears inconsistently, the cause is usually automation. Specifically, automation that behaves differently depending on circumstances nobody planned for.

## Why automation causes intermittent problems

Automation is consistent. Given the same inputs, it does the same thing every time. So when results are inconsistent, it's usually because the inputs or conditions are different in ways that aren't obvious. Some common patterns:

**Two automations update the same field.**
One Flow sets Region from the Account. An older Workflow Rule sets it from the owner's role. Which one wins depends on what triggered the save. The field looks right most of the time and wrong some of the time.

**Order of execution isn't controlled.**
When several Flows or triggers run on the same object without a [defined order](/blog/one-object-one-trigger-one-flow), the result can depend on which runs first. Changes in one release can quietly change that order.

**Automation only handles single records.**
Logic that works when one rep edits one deal can fail, or behave differently, when 500 records are updated in a data load. Partial failures leave some records updated and others not.

**Errors are swallowed.**
A Flow without a fault path can fail and leave a record half-updated, sometimes without the user seeing an error at all.

**Integrations overwrite changes.**
An external system syncs data back into Salesforce on a schedule, replacing values users or automation set. The data is "right" until the next sync.

**Entry conditions are too broad or too narrow.**
A Flow meant to run only when Stage changes actually runs on every edit, recalculating values when it shouldn't.

## How to find the cause

**1. Find a specific bad record.**
"Sometimes" is impossible to debug. A specific record with a specific wrong value is not.

**2. Look at its history.**
Field history tracking shows who changed a field and when. If the change was made by a system user or an integration user, you've learned a lot already. If it was made at the same moment as another change, automation is likely.

**3. List everything that can touch the field.**
Use your [automation inventory](/blog/the-automation-inventory), or build one for that object. Include Flows, Apex, legacy rules, integrations, and managed packages.

**4. Reproduce it in a sandbox.**
Recreate the conditions: the same type of user, the same starting values, the same kind of update. Turn on debug logs to see exactly which automation ran and in what order.

**5. Fix the design, not the symptom.**
It's tempting to add one more Flow that "corrects" the field after everything else runs. Don't. That adds another layer to the problem. Decide which automation should own the field and remove the others.

## Prevent the next one

- Give each important field **one owner** in your automation: one place that sets it.
- Set **Flow trigger order** on objects with multiple Flows.
- Add **fault paths** to every Flow that updates data, and send failures somewhere a person will see them.
- Test with **bulk data**, not just single records.

When users say the data is wrong sometimes, believe them. They're often describing an automation design problem they have no way to see. The fix starts with taking the complaint seriously and tracing it to its source.
