# Marketing

This folder holds marketing content that isn't part of the website build.

- `linkedin/`: LinkedIn post drafts, one Markdown file per post.

Which blog post goes live each week is planned in
`docs/publishing_schedule.md`. Each LinkedIn post promotes a blog post once it's
live, so follow that schedule and write the LinkedIn post right after publishing.

## Writing LinkedIn posts with the `linkedin-post` skill

The skill writes a short LinkedIn post, usually by turning one of the blog posts
in `content/blog/` into a post that links back to the site. The skill's rules
are in `.claude/skills/linkedin-post/SKILL.md`.

### Start it

Run one of these in Claude Code from the repo root:

| Command | What it does |
| --- | --- |
| `/linkedin-post` | Suggests 3 published blog posts that don't have a LinkedIn post yet, and asks you to pick one. |
| `/linkedin-post <blog-slug>` | Writes a post from that blog post. Example: `/linkedin-post how-to-safely-delete-a-field-nobody-admits-to-using` |
| `/linkedin-post <topic>` | Uses a blog post that covers the topic. If none does, it writes a post that doesn't link to the blog. |
| `/linkedin-post scorecard` | Writes a post around one to three of the scorecard's questions, linking to the scorecard. |

You can also ask in plain words, for example "write a LinkedIn post about
sandbox strategy".

### What you get

- A file at `marketing/linkedin/<slug>.md` with:
  - `source`: the blog slug, `scorecard`, or `standalone`
  - `created`: the date
  - `status: draft`
  - `hook_variants`: two alternative opening lines
  - The post text, ready to paste
- The same post in chat in a code block, ready to copy, with the word count and
  a posting tip.

### How the posts are written

- An opening line (the hook) that is short enough to show before LinkedIn's
  "see more" cutoff
- A short example of what the problem costs the business
- 3–5 numbered steps or a clear reframe
- A one-line takeaway
- A link to the full blog post
- 120–220 words, plain text, no em dashes, and no hype words
- Up to 3 hashtags and 1 emoji, or none
- No asking readers to admit problems in their own org. Your buyers read
  quietly, so the post should teach something even if nobody comments.

### Posting workflow

1. Publish the week's blog post from `docs/publishing_schedule.md` and deploy
   it. Then run the skill with that post's slug and review the draft.
2. If you like an alternative hook better, swap it in as the first line.
3. Paste the post into LinkedIn. If you want, move the link to the first comment,
   because LinkedIn may show posts with links to fewer people.
4. Post on a weekday morning and reply to comments within the first hour.
5. Change `status: draft` to `status: posted` in the file. The skill uses the
   files in `marketing/linkedin/` to avoid reusing a blog post or hook.

### Promoting the scorecard

Do this once `/org-health-scorecard` is live:

1. Add it as the first item in your LinkedIn profile's Featured section, with
   this link:
   `https://themottadvisory.com/org-health-scorecard?utm_source=linkedin&utm_medium=profile`
2. Publish the launch post,
   `linkedin/three-questions-about-your-salesforce-org.md`, on Tuesday,
   January 5, 2027, once the holidays are over.
3. Every 4 to 6 weeks, run `/linkedin-post scorecard` for another one. Blog
   posts keep linking to their own write-up: one link per post.
4. In comments and messages, share it only when someone describes a problem it
   would help with.

The `utm_` tags show in Google Analytics which link a visitor came from. Don't
add them to links within the site, because they'd overwrite that.

### Tips

- Only use blog posts with `draft: false`, so the link works. The skill only
  suggests published posts, and the schedule says which one is next.
- At two blog posts a week, that's up to two LinkedIn posts a week. If that's
  too many, post one and hold the other for the following week.
- To judge how a post did, look at impressions, profile views, and link clicks.
  The number of comments is the weakest signal.
- To change the rules, such as length or tone, edit
  `.claude/skills/linkedin-post/SKILL.md`.
