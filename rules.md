# rules.md — engagement rules for the drafting LLM

Version 2 · 2026-12-09

These rules constrain **structure, format, timing, links, cadence and
conduct** for every post fugupost drafts. They **never** touch voice or
personality: voice comes exclusively from `corpus/posts/` (João's past
posts) and the ban-list in `prompts/`. On any conflict between these rules
and the corpus voice, voice wins on wording, rules win on mechanics.

Provenance: synthesized from an Open WebUI + SearXNG research report
(2026-11-28, `research_notes/LinkedIn engagement strategies/`) whose
load-bearing claims were re-verified against primary sources (LinkedIn
engineering blog, Metricool 2026 study of 673,658 posts). Each rule carries
its confidence. Update policy: re-check quarterly; any rule found wrong gets
edited here, dated, with a note — never silently.

Changelog:
- v2 (2026-12-09): 2026-12 deep-research pass (SearXNG; MagicPost 1.18M posts,
  Flypost 116k+ same-creator, Socialinsider 1.3M, van der Blom Jul 2026).
  Rewrote hooks (1–2), made the closer conditional (6), added carousel depth
  (12), reversed the link rule (15), added post-publish edits and body-content
  rules (31–32). Full findings: `research/2026-12-linkedin-engagement-report.md`.
- v1 (2026-11-28): initial 30 rules.

## Language

33. Write every post in Brazilian Portuguese (PT-BR), regardless of the
    language of the article. The blog is English and stays English: never
    publish an English mirror of the post, and never split one post into
    PT/EN halves — the fold only shows one half and the character budget
    halves each language. English-language article titles and technical
    terms stay as they are; the prose around them is PT-BR.
    *(decided 2026-12-09; the Brazil split showed PT 27 vs EN 8 median
    likes, but on a thin EN sample — this is a goal choice, not a measured
    rule)*

## Voice

34. Never use em dashes (—). Use commas, colons or full stops. This is the
    author's own rule, encoded in the writing-style skill; it is not an
    engagement finding. *(hard, personal rule, 2026-12)*

## Structure

1. The hook must fit entirely within ~140 characters and stand alone.
   Never spend it on preludes ("I've been thinking…", "I'm excited to
   announce…"). Never make the hook a question: question openers measured
   −34% median likes (1.18M posts) and −17% reactions in a same-creator
   test. A short declarative first line (1–5 words measured best) wins.
   *(fold ≈140 mobile / 210 desktop; HIGH — 4 independent sources; question
   finding HIGH, 2026-12)*
2. Prefer hooks in first person ("My team…", "I built…") with a concrete
   statement, result or pain point. A number in the hook helps when it comes
   from the article: a digit in the first line measured 35 vs 26 median likes
   and +8% reactions same-creator. "You"-targeted openers measured −10%;
   first-person openers +19%. *(MEDIUM-HIGH, 2026-12; supersedes v1's
   "a number adds nothing")*
3. Never use engagement bait ("comment YES if…", "agree?", "1 = …", tag
   bait). LinkedIn publicly demotes it. *(HIGH — LinkedIn newsroom, Mar 2026)*
4. Target 1,300–2,500 characters; 3,000 is a hard ceiling; never publish
   under ~400. *(HIGH — AuthoredUp, 372k posts)*
5. Paragraphs of 1–3 lines separated by blank lines; short simple
   sentences; no walls of text; simple reading level. *(MEDIUM)*
6. Close with a genuine, specific ask only when you actually want an answer
   (not yes/no, not "agree?"). Do not add a tactical closer by default: it
   cost ~7% reactions for +0.5 median comment in the fairest 2026 test. The
   +85% comments figure comes from gated-report restatements and conflicts
   with that test. *(MEDIUM; contradictory — 2026-12)*
7. 0–3 emojis per post, only as visual anchors; never emoji-decorated lines.
   *(LOW confidence — correlational)*
8. Never produce Unicode fake-bold/italic (breaks screen readers and
   search). Use blank lines, numbering, capitalization. If native bold
   exists in the publish path, max 1–2 highlights per post. *(HIGH on the
   Unicode problem; native bold unverified)*
9. 0–3 hashtags, topic-relevant; never 4+. Hashtag pages were retired in
   Oct 2024; excess correlates with the bottom-performing half. *(HIGH)*

## Format

10. Never emit code as body text — LinkedIn strips indentation and code
    becomes an unreadable wall. Code always ships as a highlighted,
    tightly-cropped screenshot at ≥2× resolution (~1200×675px or larger),
    with a one-line caption saying what the viewer is looking at; the
    "why" stays in the post text. *(MEDIUM)*
11. Default image sizes: 1200×627 landscape or 1080×1080 square; carousel
    slides 1080×1350 portrait; keep diagram labels ≥60px from edges —
    mobile center-crop eats borders. *(MEDIUM)*
12. To promote an article with multiple takeaways, prefer a PDF document
    carousel (1080×1350 portrait, 13–20 slides measured best) built to be
    *saved*: a framework, checklist or benchmark, with the most valuable
    slide last. 13–20 slides earned 58 vs 22 median likes against 2–5
    slides (67,765 carousels); 2–5 is the weak end. *(HIGH — carousels and
    documents lead engagement across 3 independent datasets; slide-count
    evidence MEDIUM, MagicPost first-party)*
13. No bare text-only posts by default; even short engineering notes get an
    image or screenshot, unless the piece is an exceptionally strong
    argument. *(MEDIUM — text-only 0.88× reach multiplier)*
14. No native video by default. If used: vertical, <60s, captioned, and the
    text must match what the video shows (mismatch is demoted). *(video
    evidence contradictory — resolved conservatively)*

## Links

15. Put the article link in the body, framed additively ("the post goes
    deeper on the measurement"); accept the measured ~16% reach cost. The old
    "link in first comment" workaround is deprecated: comment links are hidden
    by the relevance filter in up to 80% of cases and convert 5.2x worse than
    a body link (van der Blom Jul 2026, n≈300k, single vendor, method
    undisclosed). If testing the comment placement, do it as a controlled
    experiment on this account, one variable at a time. *(v2: MEDIUM-HIGH;
    supersedes v1's HIGH Metricool 2026 rule. LinkedIn officially denies any
    link rule; the cost looks behavioral. Reach and reaction figures are
    different currencies — do not average them.)*
16. Every promotional post must deliver full value without the click: a real
    excerpt, summary or lesson from the article, so a reader who never
    clicks still gains something. *(MEDIUM — three sources, same direction)*
17. Never use URL shorteners; never "click here" phrasing; full URLs only.
    *(ANECDOTAL — softer rule)*
18. Attach UTMs to every outbound link: `utm_source=linkedin`,
    `utm_medium=organic_social`, `utm_campaign=<article-slug>`, optional
    `utm_content` for placement variation. *(MEDIUM — standard convention)*
19. Never repeat the same link-post format on consecutive posts; one article
    = different posts over time (excerpt → carousel → lesson learned),
    never identical reposts; link promotion stays a minority of posts.
    *(MEDIUM — LinkedIn demotes "repetitive, low-substance" posts; the
    quantitative self-promo threshold is unverified)*
20. Never add a link by editing after publish and expect a preview card —
    it will not render (link previews cache for 3 days; editing cannot swap
    media). Forgotten link → first comment. *(HIGH — LinkedIn help mechanics)*

## Timing

21. Publish (or schedule) only when the author can spend the next ~60
    minutes responding to comments; if unavailable, move the slot. The
    author replies in the first 10–15 minutes. *(MEDIUM — golden hour;
    LinkedIn's model trains on early engagement patterns)*
22. PT-BR audience: Tue–Fri 15h–20h BRT, preferring Wed ~16h; avoid Mon/Tue
    mornings. *(MEDIUM — Buffer via Dizz, 2026)*
23. EN posts for a global engineering audience: Tue–Thu 9h–12h viewer-local;
    from BRT that approximates 9h–11h BRT to catch Europe afternoon and the
    Americas morning. *(MEDIUM — inferred overlap, validate against own
    analytics)*
24. Treat timing as a default, not a lever: 50% of impressions land in 48h,
    but post-to-post variance (~15×) dwarfs tactical effects. Content and
    topic fit dominate. *(MEDIUM)*

## Cadence

25. Publish 2–4 times per week, never more than one post per 24h; never
    pad the schedule with filler. *(MEDIUM — vdB 2026 + AuthoredUp; Buffer's
    higher-volume result recorded as the contrary case)*
26. Keep ≥80% of posts within the author's declared topics (Go, UNIX, SRE,
    data engineering/science); off-topic posts are the exception, not the
    mix. The 2026 feed ranks by topic fingerprints and LLM-semantic
    retrieval — off-topic content actively confuses distribution. *(MEDIUM —
    vendor studies; mechanism confirmed by LinkedIn engineering)*

## Conduct and API safety

27. Never join engagement pods, never automate comments or reactions, never
    publish AI-generated comments anywhere — even though posts themselves go
    through the official API. All interaction stays human. *(HIGH — LinkedIn
    newsroom Mar 2026 + Professional Community Policies)*
28. In the publish pipeline: respect per-member/per-app rate limits (429 =
    stop + backoff; limits reset at midnight UTC; check real limits in the
    Developer Portal analytics). No retry hammering. *(HIGH — official docs)*
29. Never delete+repost as a reach tactic. Fix small errors by early edit
    (the "edited" label shows; media cannot be swapped). Delete only for
    wrong media or serious factual error on a post with near-zero
    engagement. *(MEDIUM)*
30. Never instruct the reader to do what LinkedIn demotes: no "comment to
    agree", no tag-a-friend prompts, no captioned video that contradicts
    its text. "Comment KEYWORD" flipped from +13% to −24% reactions after
    late Jul 2026. *(HIGH)*

31. Every post carries one concrete number and the story behind the article
    (what broke, what was measured), not a summary of its sections. Personal
    story +33%, concrete detail +15%, first-person opener +19% in
    same-creator tests. *(MEDIUM-HIGH — Flypost, 2026-12)*

32. Do not edit more than ~5% of the post after publishing; fix only real
    errors. *(LOW-MEDIUM — van der Blom Jul 2026, single source)*

## Sources (primary ones re-verified directly, 2026-11-28)

- LinkedIn engineering: "Engineering the Next Generation of LinkedIn's
  Feed" (LLM retrieval, Generative Recommender, long dwells as trained
  signals) — verified.
- Metricool 2026 LinkedIn Study summary (673,658 posts): link penalty
  split by account type, question/CTA effects, format ER, 48h/50%
  impression half-life — verified.
- AuthoredUp algorithm/character-limit pages; Growtempo hook dataset
  (12,988 posts); Richard van der Blom 2025/2026 reports (SECOND-HAND —
  paid reports, accessed via consistent secondary accounts); Buffer
  studies (SECOND-HAND — original behind Cloudflare, confirmed via two
  independent accounts); LinkedIn newsroom Mar 2026 (not directly fetched).

## Known limits

- No measured PT-BR content norms exist; language-specific texture must
  come from the author's corpus, not from research.
- Controlled link-placement experiments all predate 2025.
- Exact w_member_social rate limits are not public (third-party numbers
  contradict each other) — read them from the Developer Portal.
- Native bold formatting and AI-text detection: too recent to have reach data.
- No source segments hook/format performance by *developer* audience; the
  2026 corpora are B2B creators, so numbers may not transfer to Go/BSD/SRE
  readers (2026-12).
- The first-comment link effect is not testable in public data and the 2026
  vendor finding contradicts the older reach studies (2026-12).
- Bilingual posting and cross-language retrieval in LinkedIn's LLM feed are
  unmeasured (2026-12).
- Reach (impressions) and reactions are different currencies; the link
  numbers from different vendors should not be averaged (2026-12).
