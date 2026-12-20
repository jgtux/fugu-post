# Deep-research brief: LinkedIn engagement for technical article posts

Paste everything below the line into an Open WebUI chat with the
`deep-research` + `web-search` skills and Web search on.

Purpose: extend `rules.md` v1 (mechanics, already researched 2026-11-28) with
what it does not cover, and produce a dated, cited delta we can merge. Do not
re-research generic LinkedIn growth advice.

---

## Context

I am João, a software/data engineer in Brazil. I publish long-form technical
articles at https://fugu.cafe (Go, UNIX/BSD, SRE, data engineering, Python/ML).
I want to use my personal LinkedIn profile to bring the right readers to those
articles, without engagement bait and without sounding like a LinkedIn
influencer. The posts are drafted by a tool and always human-reviewed.

What I already have:

- 30 mechanics rules (`rules.md` v1) synthesized from a 2026-11-28 research
  pass: hooks <=140 chars, 1,300-2,500 chars body, 1-3 line paragraphs, one
  specific closing question, no external URL in the body (first comment
  instead), no engagement bait, 0-3 hashtags, no Unicode fake-bold, image
  sizes, carousel preference, timing windows, 2-4 posts/week, no pods/bots.
  Several numbers are second-hand (van der Blom, Buffer); a few are HIGH
  confidence from LinkedIn's engineering blog and Metricool 2026.
- A writing-style guide derived from my own articles: plain practical
  sentences, first person, "we" for walkthroughs, "you" for instructions,
  no em dashes, no hype, short paragraphs, concrete commands and outputs.

## Research questions (5 angles)

### 1. Hooks for technical posts (2025-2026 evidence)
- What first-two-line patterns earn dwell time/comments on developer and
  data/ML topics without bait: concrete result, failure story, contrarian
  claim, question, number?
- Any measured data newer than the Growtempo 12,988-post hook dataset?
- What kills a hook for technical readers (preludes, "excited to share",
  vague benefit statements)?

### 2. Promo format for a long technical article
- Text + one screenshot vs PDF document carousel vs plain excerpt: what
  actually earns saves/comments for developer audiences in 2025-2026?
- For a code-heavy article, what image should represent it (terminal output,
  diagram, before/after)? Any evidence on screenshot legibility and crops?
- How much of the article must be in the post so a non-clicker still gains
  something, without turning the post into a wall of text?

### 3. Language and audience
- For a Brazil-based engineer writing English technical articles, is EN,
  PT-BR, or bilingual better for reach and for the *right* audience
  (hiring managers, data/ML peers, international devs)?
- Evidence on how LinkedIn distributes non-English vs English posts from
  the same account, and on mixing languages in one profile.
- Does the first-comment link trick still hold in 2026, and does it work the
  same for PT-BR and EN audiences?

### 4. Closing questions that produce substance
- Patterns of closing questions that generate detailed replies in technical
  communities (trade-off questions, "what would you have done", request for
  counterexamples) vs bait.
- Evidence on question posts (+77% comments claim from Metricool 2026):
  still current? Any effect on *quality* of comments or dwell time?

### 5. Voice vs platform
- What changes when moving from long-form technical blog prose to a
  LinkedIn post: code blocks, links, headings, length, self-reference,
  hedging, humour?
- How do well-regarded engineer accounts (not influencers) structure a post
  that promotes their own article? Pick 5-8 concrete examples from
  2025-2026, quote the first lines, and say what they did mechanically.
- What should never be carried over from blog voice (e.g., 1,400-word
  narrative, "In this article we will...")?

## Constraints

- Primary sources first (LinkedIn engineering/newsroom, platform docs,
  peer-reviewed or large-N studies). Vendor blog studies are acceptable only
  if the sample size and date are stated.
- Every number needs a date and a sample size; if it is second-hand, label it.
- No generic listicle advice, no "10 tips", no growth-hack content.
- Distinguish correlation from causation; flag small samples.
- Do not write example posts in my voice. Mechanics only.

## Deliverable

1. Notes per angle in the deep-research format, every claim with a URL.
2. A **rules delta** table: `keep / edit / add / drop`, with the exact new
   wording and a confidence tag (HIGH/MEDIUM/LOW/ANECDOTAL), plus the source.
3. A short "open questions" list where evidence is missing or contradictory.
4. Anything that contradicts `rules.md` v1, called out explicitly with the
   old rule number.
