# rules.md — engagement rules for the drafting LLM

Version 1 · 2026-11-28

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

## Structure

1. The hook must fit entirely within ~140 characters and stand alone.
   Never spend it on preludes ("I've been thinking…", "I'm excited to
   announce…"). *(fold ≈140 mobile / 210 desktop; HIGH — 4 independent sources)*
2. Prefer hooks in first person ("My team…") or addressing the reader
   ("you/você") with a concrete statement, result or pain point. A number in
   the hook adds nothing. *(correlational, MEDIUM — 12,988-post dataset)*
3. Never use engagement bait ("comment YES if…", "agree?", "1 = …", tag
   bait). LinkedIn publicly demotes it. *(HIGH — LinkedIn newsroom, Mar 2026)*
4. Target 1,300–2,500 characters; 3,000 is a hard ceiling; never publish
   under ~400. *(HIGH — AuthoredUp, 372k posts)*
5. Paragraphs of 1–3 lines separated by blank lines; short simple
   sentences; no walls of text; simple reading level. *(MEDIUM)*
6. Close with exactly one specific question that invites a substantive
   answer (not yes/no, not "agree?"). *(MEDIUM — Metricool: question posts
   +77% comments; comments are the scarce signal)*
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
    carousel (1080×1350 portrait, 5–10 slides) built to be *saved*: a
    framework, checklist or benchmark, with the most valuable slide last.
    *(HIGH — carousels/documents lead engagement across 3 independent
    datasets; saves are the highest-weight signal)*
13. No bare text-only posts by default; even short engineering notes get an
    image or screenshot, unless the piece is an exceptionally strong
    argument. *(MEDIUM — text-only 0.88× reach multiplier)*
14. No native video by default. If used: vertical, <60s, captioned, and the
    text must match what the video shows (mismatch is demoted). *(video
    evidence contradictory — resolved conservatively)*

## Links

15. Never put an external URL in the body of a personal-profile post.
    Publish linkless, then drop the full URL in the first comment within
    minutes; the body says the link is in the comments. *(HIGH — Metricool
    2026: links on personal profiles −27% impressions, −20% interactions;
    while company pages get +51%/+41% — the penalty is account-type specific)*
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
    its text. *(HIGH)*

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
