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

## Status: Stage 0 — API probe (bash + curl, throwaway)

Goal: prove OAuth and posting work before writing any Go. Scripts in
`scripts/stage0/`, run them in order:

```
1. scripts/stage0/1-auth-url.sh      # prints authorization URL → open in browser
2. scripts/stage0/2-exchange.sh '<full redirect URL>'   # saves token to .secrets/
3. scripts/stage0/3-userinfo.sh      # prints LINKEDIN_PERSON_URN for config.env
4. scripts/stage0/4-post-text.sh 'test post'            # visible on profile = exit criteria
5. scripts/stage0/5-post-image.sh img.jpg 'caption'     # optional image probe
```

Requires: bash, curl, jq. See `docs/portal-setup.md` for the one-time Developer
Portal steps.

## Security notes

- `config.env` and `.secrets/` are gitignored; both are created with mode 600/700.
- Never paste access tokens or the client secret into chats, issues, or commits.
- The OAuth token acts as you on LinkedIn. Keep it on disk, not in shell history.
