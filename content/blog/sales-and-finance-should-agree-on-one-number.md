---
title: Sales and finance should agree on one number. Here's why they don't.
created: 2026-12-03
updated: 2026-12-03
description: When sales and finance report different bookings, the problem is usually definitions, timing, and system design, not anyone's math.
draft: true
topic: data
---

At the end of every quarter, in a lot of companies, sales and finance sit down and argue about what was booked.

Sales says one number. Finance says another. Both pulled their figures from systems they trust. Both are probably correct, according to their own definitions. And the leadership team ends up wondering which one to believe.

This isn't a people problem. It's a definitions and design problem, and it can be fixed.

## Where the numbers split

**Different definitions of "booked."**
Sales often counts a deal when the opportunity is Closed Won. Finance may count it when the contract is signed, the order is processed, or the invoice goes out. Those can be days or weeks apart, which matters a lot at quarter end.

**Bookings versus revenue.**
A three-year deal might count as one large booking in sales reporting and as revenue recognized monthly in finance. Both views are valid. They're answering different questions.

**Close dates that don't match reality.**
Reps sometimes set the close date to when they expect the deal to close, not when it actually closed. Or a deal gets marked Closed Won in the first days of a new quarter but counted in the old one.

**Multi-currency.**
If you sell in several currencies, which exchange rate applies? The rate when the deal closed? A fixed corporate rate? The rate when finance runs the report? Salesforce supports several approaches, and if they're not aligned with finance's approach, numbers will drift.

**Amount fields that mean different things.**
Is Amount the first-year value, the total contract value, or the annual recurring value? Does it include services? Discounts? Taxes? If the definition isn't written down, it varies by rep.

**Changes after close.**
Deals get amended, downgraded, or cancelled after being marked won. Finance tracks those. Salesforce often doesn't.

## How to get to one number

You don't need sales and finance to report exactly the same thing. You need them to report **clearly defined things that reconcile**.

**1. Write the definitions down.**
Agree on what Bookings, ACV, ARR, and TCV mean, which fields hold them, and when a deal counts. Put the definitions in the field descriptions in Salesforce so they're visible where the data lives.

**2. Separate the fields.**
If you need first-year value and total value, use two fields. Don't make one field do both jobs depending on who fills it in.

**3. Lock closed deals.**
After a deal is Closed Won, restrict who can change amount and close date. Changes should go through a defined process that finance can see.

**4. Capture the actual close date.**
Use automation to stamp the date a deal moved to Closed Won, separate from the forecasted close date reps manage.

**5. Agree on currency handling.**
Make sure Salesforce's currency settings match the approach finance uses, or document clearly how they differ.

**6. Build a reconciliation report.**
A simple report that lines up Salesforce bookings with finance's records, deal by deal, makes differences visible early instead of at quarter end.

## The payoff

When the definitions are clear and the system enforces them, the quarter-end argument turns into a quick check. Leadership gets one number they can rely on, or two clearly explained numbers that reconcile.

That's often the single biggest step toward [rebuilding trust in your pipeline](/blog/why-your-board-doesnt-believe-your-pipeline-number) and the reports that come from it.
