# TODO — fugu-post

Where the tool stands, as of 2026-11-28. The approved plan lives in the lab
workspace under `.agents/plans/` (fugu-post); the Rivuna naming context lives
in `~/claude/lab/ideas/paranox-rename-shortlist.md`.

## Done

- **Stage 0**: bash+curl API probes (OAuth, userinfo, text, image) —
  superseded by the Go path, kept in `scripts/stage0/` as reference
- **Stage 1**: `auth` (OAuth 2.0 with a local redirect listener, state
  CSRF-checked), `userinfo`, `post-text`, `post-image` (webp→png by magic
  bytes), file token cache (0600/0700), CI (vet + test + build)
- **Stage 2**: `draft new/list/show/edit/approve`, `publish` (approved-only,
  final confirmation), SQLite state machine with provenance, fallback model,
  three-layer drafting prompt (corpus voice → rules.md → ban-list),
  `prompts/ban-list.md` seeded with 22 clichés
- **`rules.md` v1**: 30 engagement rules from verified research (LinkedIn
  engineering blog and Metricool 2026 re-verified directly; vdB/Buffer
  numbers tagged second-hand)
- **`corpus import`**: Shares.csv → one markdown file per post, text
  verbatim, reshares without commentary skipped, duplicates collapsed

## Open

1. **LinkedIn app credentials** → `fugupost auth` → `fugupost userinfo` →
   one live text post. Stage 1 exit criteria; blocks everything live.
2. **Open WebUI API key** → `llm_api_key` in config.toml; then verify
   drafting end to end against `glm-5.3-flash`.
3. **Shares.csv** — requested from LinkedIn's larger data export (up to
   24h). When it lands: `fugupost corpus import corpus/Shares.csv`.
4. **Stage 3 — blog integration**: `internal/feed` polls
   `https://fugu.cafe/rss.xml` (dedupe by URL in the store),
   `draft new --from-rss`, article markdown ingestion reading the
   frontmatter (`title`, `description`, `og_image`).
5. **Rivuna rename gate** (in the Paranox TODO): INPI classes 9/35/42 and
   the human voice-note test. Only the LinkedIn page name depends on this
   from fugu-post's side; the tool itself is name-agnostic.
6. **Image drafts**: draft kind + `post-image` in the publish flow, so a
   review-approved draft can carry its screenshot/carousel.
7. **First-comment link placement** for article promotions (rules 15/18):
   publish linkless, then post the UTM-tagged URL as a comment via the same
   client, recorded in the store.
8. **Measurement**: record impressions/reactions per published post manually
   (member profiles expose no analytics API) so `rules.md` updates are
   grounded in own-account data, not only published studies.
