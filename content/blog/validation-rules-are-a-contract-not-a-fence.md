---
title: Validation rules are a contract, not a fence
created: 2026-12-03
updated: 2026-12-03
description: Validation rules work best when they express agreements about what good data means, not when they're used to block users at every turn.
draft: true
topic: data
---

Validation rules are one of the simplest tools in Salesforce. They check data when a record is saved, and if something doesn't meet the rule, the save is blocked with an error message.

Used well, they protect your data. Used badly, they frustrate users, break integrations, and push people to enter junk just to get past the error.

The difference usually comes down to how you think about them. A fence keeps people out. A contract records an agreement. Validation rules work best as contracts.

## The fence mindset

In many orgs, validation rules are added reactively. A report is missing data, so a rule is added to require the field. Someone enters a bad value, so a rule blocks it. Over time, rules pile up, often added in a hurry before quarter close.

The results are predictable:

- **Users enter placeholder values** like "TBD" or "n/a" or "0" to get past required fields. The data looks complete and is actually worse than blank.
- **Integrations and data loads fail** because they don't meet rules designed for manual entry.
- **Error messages confuse people.** "Invalid value" doesn't tell a rep what to do.
- **Nobody remembers why the rule exists**, so nobody dares remove it.

## The contract mindset

A validation rule should express an agreement between the business and the people entering data: *"When a deal reaches this stage, we agree these facts will be known."*

That shift changes how rules get designed.

**Rules match the process.** Rather than requiring a field always, require it at the point in the process where it's reasonable to know. A close reason makes sense at Closed Lost, not at Prospecting.

**Rules are agreed with the people they affect.** Sales leaders should agree that a field is required at a given stage, and why. Rules imposed without agreement get worked around.

**Error messages explain the agreement.** Instead of "Field required," say: "Before moving to Proposal, add the Decision Maker. Pricing approvals depend on it."

**Rules have documented owners and reasons.** Every rule should have a description that explains why it exists and who asked for it.

**Rules account for automation.** [Integrations](/blog/integrations-are-where-data-quality-goes-to-die), data loads, and automation often need to save records that wouldn't pass a rule designed for users. Decide deliberately how to handle that, typically with a carefully scoped bypass, rather than letting them fail at random.

## A quick audit

Look at the validation rules on your core objects and ask:

1. Does each rule have a description explaining why it exists?
2. Does the error message tell the user what to do?
3. Is the field it requires actually used in reports or decisions?
4. Are users entering placeholder values to get past it?
5. Does it ever block an integration or data load?

Rules that fail several of these checks should be redesigned or removed.

## Fewer, better rules

The goal isn't more validation. It's validation that captures what matters, at the right moment, in a way users understand. A handful of well-designed rules tied to your sales process will protect data quality better than dozens of rules added in a hurry.

Good data comes from agreement, not enforcement alone. Validation rules are just where that agreement gets written down.
