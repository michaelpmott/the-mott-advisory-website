---
name: linkedin-post
description: Write a LinkedIn post for The Mott Advisory (fractional Salesforce architecture for mid-market companies), usually by turning a published blog post into a short post that links back to the site. Use when the user asks for a LinkedIn post, a post for LinkedIn, or to repurpose or promote a blog post on LinkedIn. Accepts an optional blog slug or topic as an argument.
---

# Write a Mott Advisory LinkedIn post

Posts are saved to `marketing/linkedin/<slug>.md`, ready to paste into LinkedIn.
They aren't part of the site build. `content/content.go` embeds only
`content/blog/*.md`.

## 1. Pick the source

- If the user gives a blog slug or title, use that post from `content/blog/`.
- If the user gives a topic, check whether a blog post already covers it. If one
  does, use it as the source. If none does, write a standalone post and set
  `source: standalone`.
- If the user asks for a post about the scorecard, use `source: scorecard`. Its
  questions are in `internal/content/org-health-scorecard.go`. Build the post around one to
  three of them that earlier scorecard posts haven't used.
- If the user gives nothing, list the posts in `content/blog/` that have
  `draft: false`. Leave out any that already appear as `source:` in a file in
  `marketing/linkedin/`. Suggest 3, each with a one-line reason it would work
  on LinkedIn, and ask which one to write.

Before you write, read the source post in full and `docs/linkedin_profile.md`,
so the post matches the user's positioning. Also skim the existing files in
`marketing/linkedin/` so you don't reuse a hook or angle.

## 2. Who it's for and what it should do

The reader is a **mid-market business leader** (VP Sales, RevOps lead, CFO,
COO, CTO) whose Salesforce org has become hard to rely on. These readers rarely
comment. They read, remember the name, and later visit the profile or the site.

So the goal is **impressions, profile views, and clicks to the blog**, not
comment counts.

- Never ask readers to publicly admit flaws in their own org or employer ("drop
  your worst field below"). People won't confess that under their own name.
- Give value in the post itself. A reader who never clicks should still learn
  something useful.

## 3. Structure

1. **Hook (1–2 lines, under ~210 characters).** This is all that shows before
   "see more", so it must work on its own. Use a specific, concrete detail or a
   sharp claim. For example: "Every Salesforce org has a Temp_Flag__c from
   2019. Today it drives two reports, a Flow, and somebody's commission."
2. **Tension (2–4 short lines).** A brief example or story that shows the cost
   in business terms: money, trust in numbers, release risk, wasted hours.
3. **Value.** A numbered list of 3–5 short steps, or a clear reframe, taken
   from the source post. This is the core of the post.
4. **Takeaway.** One line with the opinion or lesson.
5. **Optional question.** Only a low-risk question that invites advice, such as
   "What step would you add?" Never one that requires a confession.
6. **Link.** Use one link per post. For the scorecard:
   `Score your org in ten questions: https://themottadvisory.com/org-health-scorecard?utm_source=linkedin&utm_medium=post&utm_campaign=<file name without .md>`.
   For a blog source:
   `Full write-up: https://themottadvisory.com/blog/<slug>`. Put it at the end
   of the post. Also tell the user they can move it to the first comment
   instead, because LinkedIn may show posts with links to fewer people.

## 4. Voice and style

Follow the voice rules in `.claude/skills/blog-post/SKILL.md` (section 3):
direct, calm, confident, plain words, concrete examples, and US English. In
particular:

- No hype words: "unlock", "leverage", "game-changer", "seamless", "robust",
  "delve", "in today's fast-paced world".
- No em dashes. Use periods, commas, or colons.
- Don't invent statistics, studies, client names, or quotes.

LinkedIn-specific rules:

- 120–220 words.
- Each line is one or two sentences. Put a blank line between lines.
- Plain text only. LinkedIn doesn't render Markdown, so use no `#` headings,
  `**bold**`, or `[links](...)`. Numbered lists as `1.` and `2.` are fine.
- Use no hashtags, or at most 3 at the very end.
- Use no emoji, or at most 1.
- Write in first person. The user is a fractional Salesforce architect speaking
  from experience. Don't make claims about specific clients.
- No sales pitch. The link and the profile do that work.

## 5. File format

Save to `marketing/linkedin/<slug>.md`. For a blog source, use the blog post's
slug. For a scorecard or standalone post, make a short slug from the hook, at most about 6
words. If a file with that name already exists, add `-2`, `-3`, and so on.

```markdown
---
source: <blog-slug, scorecard, or standalone>
created: YYYY-MM-DD
status: draft
hook_variants:
  - "Alternate first line one"
  - "Alternate first line two"
---

The post text, exactly as it should be pasted into LinkedIn.
```

- Set `status: draft`. The user changes it to `posted` after posting.
- Quote each hook variant in double quotes.

## 6. Check and hand off

1. Check the post:
   - The hook is under ~210 characters.
   - The post has 120–220 words.
   - There are no em dashes and no Markdown formatting.
   - Any link is correct, and the blog post it points to has `draft: false`.
2. Show the user the full post text in chat in a code block, so it's easy to
   copy. Then show the two hook variants, the word count, and the file path.
3. Add one posting tip, for example: post on a weekday morning, and reply to
   every comment within the first hour.
4. Don't commit unless they ask.
