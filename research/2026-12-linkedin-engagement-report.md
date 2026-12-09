# LinkedIn engagement research — 2026-12

Deep-research pass run 2026-12-09 with SearXNG (`search_web`) and direct page
reads (`fetch_url`). Purpose: fill the gaps left by the 2026-11-28 pass that
produced `rules.md` v1. Every number below is dated and carries its source;
where a figure is second-hand or vendor-reported, it says so.

Method: primary sources preferred (LinkedIn newsroom/engineering, platform
help pages, large-N post corpora). Three large corpora anchor the numbers:

- MagicPost hook study, Jun 2026 — 1,179,958 posts, medians.
- Flypost same-creator study, Oct 2026 — 116k+ posts, n=685–1,772 creators.
- Socialinsider 2026 benchmarks — 1,300,000 posts, 16,645 business pages.
- Richard van der Blom, Jul 2026 — n≈300k posts, paid report, method
  undisclosed; cited only through his public post/restatements.

## Key findings

### Hooks
- Question as first line: 19 median likes / 4 comments vs 29 / 6 without
  (−34%), stable across follower bands; same-creator test −17% reactions,
  only 31% of creators benefited — [MagicPost](https://magicpost.in/blog/linkedin-hooks),
  [Flypost](https://www.flypost.io/learn/linkedin-algorithm-study-data).
- A digit in the first line: 35 vs 26 median likes; +8% reactions
  same-creator (n=1,772) — same sources.
- First line 1–5 words: 30 median likes vs 25 at 11–15 words — MagicPost.
- "Comment KEYWORD to get it" flipped from +13% to −24% reactions after
  late Jul 2026 (n=120, small) — Flypost.
- "You"-targeted openers −10%; first-person openers +19% (n=1,734) — Flypost.
- AI-written posts −25% reactions (first-party detector; directionally
  consistent, not a controlled measure) — Flypost.

### Format
- Same-creator lift: image +35% (n=1,047 creators, 73% benefited), video
  +15%, carousel +11% (n=224, small) — Flypost.
- Personal-profile reach multipliers (vdB 2025 via AuthoredUp, 994,894
  posts): documents 1.45x, images 1.18x, video 1.10x, text 0.88x.
- Business pages: native documents 7.00% ER, +14% YoY; video views −36% —
  [Socialinsider 2026](https://cdn.socialinsider.io/documents/linkedin_benchmarks_2026.pdf).
- Carousel depth: 13–20 slides 58 median likes vs 22 at 2–5 slides
  (67,765 carousels) — MagicPost.
- Links: same-creator −13% reactions (n=1,366); single external link −16%
  reach (was −18.8% in Apr 2026), 3+ links −24%; comment links hidden by the
  relevance filter in up to 80% of cases and convert 5.2x worse than a body
  link — [van der Blom, Jul 2026](https://www.linkedin.com/pulse/67-link-penalty-just-changed-most-people-missed-richard-van-der-blom-9iese).
  LinkedIn's VP of Content denies an algorithmic link rule; the cost is
  behavioral — [Flypost quoting Roth](https://www.flypost.io/learn/linkedin-algorithm-study-data).
- No study measures image *content*; no measured comparison of code
  screenshot vs diagram vs excerpt card for technical posts.

### Language (Brazil)
- PT: 9,079 posts, 0.26% median ER, 27 median likes. EN: 864 posts, 0.23%
  ER, 8 median likes. Confound: English-posting authors often target larger
  global followings — [MagicPost 8-country study](https://magicpost.in/blog/should-you-post-in-english-on-linkedin).
- Study splits north (local wins) vs south (English wins); Brazil on the
  line. Mixed strategy is its recommendation, not a measured result.
- Cross-language retrieval behavior in LinkedIn's 2026 LLM feed is
  undocumented — [LinkedIn Engineering, Mar 2026](https://www.linkedin.com/blog/engineering/feed/engineering-the-next-generation-of-linkedins-feed).

### Closing questions
- Contradictory: +85% comments per second-hand vdB 2025 restatements
  ([LinkedIn Top Content](https://www.linkedin.com/top-content/marketing/linkedin-content-and-ads/trends-in-linkedin-post-length/))
  vs +0.5 median comment and −7% reactions in Flypost's fair test (924
  creators). Question openers also earn fewer comments (4 vs 6).
- Platform signal is conversation *quality* ("how constructive the
  conversation under it is"), not question presence — LinkedIn Help Center,
  quoted by Flypost.
- Replies to comments correlate with up to 2.4x reach — AuthoredUp
  first-party.
- Working examples: Phil Eaton's "I wrote a blog post in response to a
  friend asking… Curious for your thoughts." (10 comments);
  Murat Demirbas's `[new blog post]` + opinion + "Feedback welcome."
  (3–5 comments, 20–144 reactions).

### Voice
- Same-creator: personal story +33% (n=1,549), concrete detail +15%, first
  person +19%; neither story nor detail −13% — Flypost.
- Best structure: 16–20 sentences, paragraphs ≤4 lines, ~4th-grade
  readability; above 10th grade −35% reach — AuthoredUp (621,833+ posts).
- Observed engineer pattern (7 posts): first-person verb in line 1, one
  transferable claim or number out of the article, link in body followed by
  opinion (or at end of a short explainer), no code blocks in the post,
  closing invitation optional and specific.

## Rules delta applied in v2

| Action | Change | Confidence |
|---|---|---|
| edit | Hook: short first-person statement, number if the article has one; never a question | HIGH |
| edit | Closing question: only a genuine, specific ask; tactical closers cost ~7% reactions | MEDIUM (contradictory) |
| edit | Link in body, additive framing; first-comment workaround deprecated | MEDIUM-HIGH (single vendor; LinkedIn denies a rule) |
| add | 13–20-slide document carousel for save-worthy pieces | MEDIUM |
| add | One concrete number + the story behind the article; I/my/we opener | MEDIUM-HIGH |
| add | ≤5% edits after publishing | LOW-MEDIUM |
| keep | 1,300–2,500 chars, 0–3 hashtags, image sizes, no bait, no pods/bots | — |

## Open questions

- First-comment link effect is untestable in public data; contradicting
  evidence, no independent replication.
- Saves-as-signal and "1 save = 5x a like" are first-party/unverifiable.
- Corpus transfer: Flypost is English B2B creators; MagicPost does not
  disclose market mix. Neither is developer-specific.
- Bilingual posting and cross-language retrieval are unmeasured.
- Reach (vdB impressions) and reactions (Flypost) are different currencies;
  do not average the 16% and 13% link figures.
