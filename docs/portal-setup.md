# One-time LinkedIn Developer Portal setup

These steps are manual (they require your LinkedIn login). The whole flow is
self-serve — no API approval process — and takes ~15 minutes.

## 1. Create the app

1. Go to <https://www.linkedin.com/developers> and sign in.
2. **Create app**. LinkedIn requires you to associate the app with a
   **LinkedIn Company Page** that you administer. If you don't have one, create
   a minimal page first (e.g. a one-line page) — you can pick it in the form.
   Any logo image works.
3. After creation, open the app → **Settings** and verify the app is not in
   "draft" review state for anything else.

## 2. Add the products (self-serve, instant)

App → **Products** tab → add both:

- **Share on LinkedIn** — grants `w_member_social` (post/comment/like on your behalf)
- **Sign In with LinkedIn using OpenID Connect** — grants `openid profile`
  (needed to resolve your person URN in step 3-userinfo.sh)

Both are Open Permissions: they activate immediately, no review queue.

## 3. Register the redirect URL

App → **Auth** tab:

1. Copy **Client ID** and **Client Secret** into `config.env`.
2. Add this exact redirect URL (matches `config.example.env`):
   `http://localhost:1234/callback`
   Nothing actually listens on that port — Stage 0 pastes the browser redirect
   URL back into a script instead. The Go tool later will listen for real
   (same URL, so no portal change needed then).

## 4. Configure and probe

```
cp config.example.env config.env   # fill in client id/secret
./scripts/stage0/1-auth-url.sh     # open the URL, approve
./scripts/stage0/2-exchange.sh '<full redirect URL from address bar>'
./scripts/stage0/3-userinfo.sh     # copy LINKEDIN_PERSON_URN into config.env
./scripts/stage0/4-post-text.sh 'fugu-post stage 0 probe — please ignore'
```

If step 4 returns **403**, the "Share on LinkedIn" product was not enabled on
the app (recheck step 2). If it returns 201 and the post is visible on your
profile, Stage 0 exit criteria are met.

## Rate limits and token lifetime (current docs, re-verify when building)

- 150 requests/day/member (UTC), 100k/day/application — irrelevant for personal use.
- Access tokens live ~60 days; the CLI will have an `auth` command to re-run
  steps 1–2 when needed.
