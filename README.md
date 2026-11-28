# fugu-post

Personal LinkedIn publishing tool. Publishes to João's profile through the
official LinkedIn API (`w_member_social`), with LLM-drafted posts generated via
self-hosted Open WebUI and **mandatory human review before publishing**.

Planned architecture (Go, see `.agents/plans/` in the lab workspace):

- draft-first / publish-second: `publish` only accepts approved drafts, there is
  no auto-publish mode
- voice comes from a corpus of past posts + a ban-list of generic LinkedIn
  phrases; other people's posts may only serve as labeled structure inspiration
- engagement rules from research are injected as format/structure constraints,
  never voice constraints

## Status: Stage 1 — Go CLI (auth + manual posting)

`fugupost` is the main tool now. The bash probes in `scripts/stage0/` proved
the API surface and stay as reference; the Go path supersedes them.

```
fugupost auth        # OAuth flow with a local redirect listener; caches the token
fugupost userinfo    # prints your person URN for config.toml
fugupost post-text 'text' [--visibility PUBLIC|CONNECTIONS]
fugupost post-image img.jpg 'caption'   # webp converted to png automatically
```

Setup:

```
cp config.example.toml ~/.config/fugupost/config.toml   # fill in client id/secret
go build ./cmd/fugupost
./fugupost auth
./fugupost userinfo
```

Requires: Go 1.27. See `docs/portal-setup.md` for the one-time Developer
Portal steps (create the Rivuna page, add the two products, register the
redirect URL).

## Security notes

- `config.env` and `.secrets/` are gitignored; both are created with mode 600/700.
- Never paste access tokens or the client secret into chats, issues, or commits.
- The OAuth token acts as you on LinkedIn. Keep it on disk, not in shell history.
