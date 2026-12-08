---
name: blog-post
description: Write a new thought-leadership blog post for The Mott Advisory site (fractional Salesforce architecture for mid-market companies). Use when the user asks to write, draft, or generate a blog post or article, or asks for the next post from the idea backlog. Accepts an optional topic or idea number as an argument.
---

# Write a Mott Advisory blog post

Posts live in `content/blog/<slug>.md` and are embedded into the Go binary. The
file name (minus `.md`) is the URL slug: `/blog/<slug>`.

## 1. Pick the topic

- If the user gave a topic, use it.
- If they gave a number or said "next", use `ideas.md` in this skill folder.
  "Next" means the first idea not marked done.
- If they gave nothing, suggest 3 ideas from `ideas.md` that aren't done yet,
  each with a one-line reason, and ask which one to write.

Before you write, list `content/blog/` and skim the titles and descriptions of
existing posts. Don't repeat one. Where it fits, link to a related post with
`[text](/blog/<slug>)`.

## 2. Who it's for and what it should do

The reader is a **mid-market business leader** (VP Sales, RevOps lead, CFO,
COO, CTO) whose Salesforce org has become hard to rely on. Some readers are
admins, but the person who books a discovery call is usually the leader.

Each post should:
- Name a problem the reader already feels, in their words ("the pipeline number
  is wrong", "every release breaks something").
- Explain the root cause plainly. Show expertise without showing off.
- Give something they can act on this week: a checklist, questions to ask, a
  short process, or a table.
- End with a light, natural pointer to an architecture review or discovery call.
  One or two sentences. Never a hard sell.

## 3. Voice and style

Match `content/blog/first-post.md`. Read it before you write.

- Direct, calm, and confident. Opinionated, but not snarky.
- Short paragraphs, usually 1–3 sentences. Plain words. Active voice.
- Concrete examples from real orgs ("a validation rule added the week before
  quarter close"), not abstractions.
- Explain Salesforce terms briefly when a leader might not know them.
- No hype or filler: avoid "in today's fast-paced world", "unlock",
  "leverage", "game-changer", "seamless", "robust", and "delve".
- Don't use em dashes. Use periods, commas, or colons.
- Use `##` section headings (never `#`, because the template renders the title).
  Use lists and at most one table where they make the post easier to scan.
- Length: 700–1,200 words unless the user asks for something else.
- Don't invent statistics, studies, client names, or quotes from people. Use
  illustrative examples that are clearly hypothetical, or no numbers at all.
- Write in US English.

## 4. File format

```markdown
---
title: Sentence-case title, specific and benefit- or tension-driven
created: YYYY-MM-DD
updated: YYYY-MM-DD
description: One or two sentences (under ~160 characters) for the blog index and meta tags.
draft: true
topic: automation
---

Opening paragraph that names the problem...
```

- `title`, `created` and `updated` are required. The site won't start without
  them. For a new post, set both dates to today unless the user gives one.
- When you edit an existing post in a way readers should know about, set
  `updated` to today and leave `created` alone. `updated` can't be before
  `created`. The blog lists posts by `updated`, newest first, and shows
  "Updated <date>" when it's later than `created`. Both dates also feed the
  sitemap and search-engine metadata.
- `topic` is required for new posts and must be one of: `leadership`,
  `tech-debt`, `automation`, `data`, `governance`, `buying` (defined in
  `internal/blog/topics.go`, matching the sections of `ideas.md`; org
  consolidation posts use `data` until it gets its own topic). An unknown topic
  stops the site from starting. The topic sets the call to action at the end
  of the post.
- `cta` is optional: a one-line heading that replaces the topic's
  call-to-action heading when a post deserves a more specific hook.
- A published post may only link to published posts. `go test ./...` fails
  otherwise. Linking a draft to another draft is fine, but the linked post has
  to be published first (or on the same day, if they link to each other).
- If the title or description contains a colon, wrap the value in double quotes.
- To publish when asked for "the next post", take the first unticked post in
  `docs/publishing_schedule.md`: set `draft: false`, set `created` and
  `updated` to today, run `go test ./...`, and tick it off in the schedule.
- Set `draft: true` so the user can review the post. Drafts show in
  development (`APP_ENV=development`), labeled as drafts, and are hidden in
  production. Set `draft: false` only when the user asks to publish.
- Slug: the title, lowercased and hyphenated, so the URL reads like the title.
  Drop apostrophes and quotes, turn other punctuation into hyphens, and leave
  out any subtitle after a colon or aside in parentheses. Keep the title's word
  order and stay within about 8 words, trimming filler at the start or end if
  needed. For example, "Why your board doesn't believe your pipeline number"
  becomes `why-your-board-doesnt-believe-your-pipeline-number.md`. Don't add
  dates.
- Markdown is GitHub-flavored, and Typographer turns straight quotes into curly
  quotes, so type plain `"` and `'`. Raw HTML is stripped, so use only Markdown.

## 5. Check and hand off

1. Run `go test ./...` from the repo root. The server tests load the embedded
   posts, so this catches front-matter errors.
2. If you used an idea from `ideas.md`, mark it done there by adding
   `(done: <slug>)` to its line.
3. Add the new draft to `docs/publishing_schedule.md`: in the first open slot,
   or later than any draft it links to. If it links to drafts, add its rule
   under "If you reorder".
4. Tell the user the file path, the title, the description, and the word count.
   Remind them it's a draft. They can review it with
   `APP_ENV=development go run ./cmd/server` at `/blog/<slug>`, then set
   `draft: false` to publish it.
   Don't commit unless they ask you to.
