# TODO - fugu-post

Where the tool stands, as of 2026-11-28. The approved plan lives in the lab
workspace under `.agents/plans/` (fugu-post); the Rivuna naming context lives
in `~/claude/lab/ideas/paranox-rename-shortlist.md`.

## Done

- **Stage 0**: bash+curl API probes (OAuth, userinfo, text, image),
  superseded by the Go path, kept in `scripts/stage0/` as reference
- **Stage 1**: `auth` (OAuth 2.0 with a local redirect listener, state
  CSRF-checked), `userinfo`, `post-text`, `post-image` (webp->png by magic
  bytes), file token cache (0600/0700), CI (vet + test + build)
- **Stage 2**: `draft new/list/show/edit/approve`, `publish` (approved-only,
  final confirmation), SQLite state machine with provenance, fallback model,
  three-layer drafting prompt (corpus voice -> rules.md -> ban-list),
  `prompts/ban-list.md` seeded with 22 clichés
- **`rules.md` v2** (2026-12-09): 32 engagement rules. The December
  deep-research pass flipped the link rule (body link, not first comment),
  made the closing question conditional, rewrote hooks (first-person
  statement with a number, never a question), and set carousel depth at
  13-20 slides. Report and sources: `research/2026-12-linkedin-engagement-report.md`
- **`corpus import`**: Shares.csv -> one markdown file per post, text
  verbatim, reshares without commentary skipped, duplicates collapsed
- **`publish --as-image`** (2026-12-09): ARTICLE shares ignore uploaded
  thumbnails: LinkedIn crawls `og:image`, and fugu.cafe covers are WebP,
  so cards went out with text only. `--as-image` posts the chosen image as
  the media instead; `publish` warns when the card image is WebP

## Open

1. **LinkedIn app credentials** -> `fugupost auth` -> `fugupost userinfo` ->
   one live text post. Stage 1 exit criteria; blocks everything live.
2. **Open WebUI API key** -> `llm_api_key` in config.toml; then verify
   drafting end to end against `glm-5.3-flash`.
3. **Shares.csv**, requested from LinkedIn's larger data export (up to
   24h). When it lands: `fugupost corpus import corpus/Shares.csv`.
4. **Stage 3, blog integration** (code done 2026-12-09; needs a live
   run once the API key exists): `internal/feed` reads
   `https://fugu.cafe/rss.xml`, `draft new --from-rss` picks the newest
   unseen item, `seen_articles` dedupes by URL, and `--article` now reads
   frontmatter (`title`, `description`, `og_image`). Voice examples are
   still unfiltered by language.
5. **Rivuna rename gate** (in the Paranox TODO): INPI classes 9/35/42 and
   the human voice-note test. Only the LinkedIn page name depends on this
   from fugu-post's side; the tool itself is name-agnostic.
6. **Image drafts**: draft kind + `post-image` in the publish flow, so a
   review-approved draft can carry its screenshot/carousel.
7. **Body link with UTM** for article promotions (rules 15/18, v2): the
   UTM-tagged URL goes in the body, framed additively. First-comment
   placement is deprecated and only returns as a controlled experiment.
8. **Measurement**: record impressions/reactions per published post manually
   (member profiles expose no analytics API) so `rules.md` updates are
   grounded in own-account data, not only published studies.
