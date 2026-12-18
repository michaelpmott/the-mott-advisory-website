---
title: Why your board doesn't believe your pipeline number
created: 2026-12-10
updated: 2026-12-10
description: When leadership quietly rebuilds the forecast in a spreadsheet, the problem usually isn't the reps. It's how the org was built.
draft: false
topic: leadership
---

There's a moment in a lot of board meetings where someone asks how confident you are in the pipeline number, and everyone in the room knows the honest answer is "not very."

It might be a PE operating partner, your investors, or the owner across the table. The problem is the same.

So the number gets rebuilt in a spreadsheet the night before. A sales leader adjusts it by feel. Finance applies its own haircut. By the time it reaches the board, Salesforce is the starting point for the forecast rather than the source of it.

That's an expensive way to run a CRM. And it's rarely because your reps are careless. Pipeline numbers lose trust for structural reasons, and structural problems have [structural fixes](/services/salesforce-data-quality).

## Duplicate and zombie opportunities

The most common problem is also the most boring: the same deal is in the system twice, or a deal that died months ago is still open.

Duplicates creep in when two reps work the same account, when an opportunity is cloned for a renewal and the original is never closed, or when an integration creates records without checking what already exists. Zombie deals survive because nobody is forced to make a decision about them. A close date gets pushed one more month, again and again.

Both inflate pipeline, and both are invisible in a summary report.

## Stages that mean different things to different people

Ask three reps what "Proposal" means and you may get three answers. For one it means a price was mentioned. For another it means a signed-off quote was sent.

When stage definitions live in people's heads, the probability attached to each stage is meaningless. A 60% stage that some reps reach in week one and others reach in week eight doesn't predict anything.

The fix is to define each stage by **exit criteria a manager could verify**, not by activity. "Economic buyer identified and met" is checkable. "Discovery in progress" is not.

## Forecast categories that reflect hope, not evidence

Forecast categories like Commit and Best Case are supposed to capture a rep's judgment. In practice, they often capture what the rep thinks their manager wants to hear.

That's a culture problem as much as a system one, but the system can help. When a deal moves to Commit, require the fields that make Commit defensible: a confirmed close plan, a known decision process, a next step with a date. Make the evidence part of the record, not a conversation in a one-on-one.

## Reports nobody agrees on

Even with clean data, two reports can disagree. One filters on close date this quarter, another on created date. One includes renewals, another doesn't. One uses amount, another uses a custom "ARR" field that's calculated differently.

When leaders see two numbers, they trust neither. Pick **one pipeline report** that's the official source, document exactly what it includes, and retire the near-copies that compete with it.

## What to do this quarter

You don't need a full rebuild to start earning trust back. Start here:

1. **Run a stale-deal sweep.** Find every open opportunity whose close date has passed or that hasn't changed in 90 days. Make owners close or update each one.
2. **Write down your stage exit criteria.** One sentence per stage. Put it in the stage's description so it shows up in Salesforce.
3. **Name the official pipeline report.** Lock its definition and delete or rename the alternatives.
4. **Add required fields at the Commit gate.** Keep it to two or three. More than that and reps will fill them with junk.
5. **Check how opportunities get created.** If an integration, a renewal process, or a cloning habit creates duplicates, fix that [at the source](/blog/duplicates-arent-a-data-problem-theyre-a-process-problem).

## The number is a byproduct

A trustworthy pipeline number isn't something you produce at the end of the quarter. It's the byproduct of an org where the stages mean something, the data has owners, and the reports agree.

If your team has been rebuilding the forecast outside Salesforce for a while, the causes usually run deeper than one sweep will fix. To see where yours might be, [score your org in ten questions](/org-health-scorecard).
