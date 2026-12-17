---
source: workflow-rules-and-process-builder-are-retired
created: 2026-12-17
status: posted
---
The riskiest way to leave Process Builder is to convert everything exactly as it is.

Nine overlapping automations on Opportunity, run through Salesforce's Migrate to Flow tool, become nine overlapping Flows. New technology, same mess.

Support for Workflow Rules and Process Builder ended at the end of 2025. The old automation still runs, but nobody is fixing its bugs.

So teams reach for the quick conversion. The duplicate emails and conflicting field updates come along with it.

A migration is the best chance you'll get to fix the design. The order I'd work in:

1. Inventory every active rule and process, by object. Note what triggers it and what it does.

2. Retire what nobody needs. Don't migrate an email no one reads.

3. Design one object at a time. Several old rules often collapse into one clear Flow.

4. Start with low-risk objects. Leave Opportunity, Quote, and anything finance depends on until the approach is proven.

5. Turn the new Flow on and the old rule off in the same release. Running both "just to be safe" is how you get duplicates.

The goal isn't to be on Flow. It's to know what happens when someone saves a record.

Full write-up: https://themottadvisory.com/blog/workflow-rules-and-process-builder-are-retired
