#!/usr/bin/env bash
# Step 2/4: exchange the OAuth code for an access token.
# Usage: ./2-exchange.sh '<full redirect URL from the browser address bar>'
# Validates the state parameter, then saves the token to .secrets/access-token
# (mode 600, gitignored). Tokens are short-lived (~60 days); re-run 1+2 to refresh.
set -euo pipefail
. "$(dirname "$0")/lib.sh"
load_config
secrets_dir

url="${1:?usage: 2-exchange.sh '<full redirect URL>'}"
code="$(printf '%s' "$url" | sed -n 's/[?&]code=\([^&]*\).*/\1/p')"
state="$(printf '%s' "$url" | sed -n 's/[?&]state=\([^&]*\).*/\1/p')"

[ -n "$code" ] || die "no code= parameter in the redirect URL"
[ -n "$state" ] || die "no state= parameter in the redirect URL"
expected="$(cat "$SECRETS_DIR/state")"
[ "$state" = "$expected" ] || die "state mismatch (redirect may not belong to this run)"

resp="$(curl -sS -X POST https://www.linkedin.com/oauth/v2/accessToken \
    -d grant_type=authorization_code \
    -d code="$code" \
    -d redirect_uri="$LINKEDIN_REDIRECT_URI" \
    -d client_id="$LINKEDIN_CLIENT_ID" \
    -d client_secret="$LINKEDIN_CLIENT_SECRET")"

token="$(printf '%s' "$resp" | jq -r '.access_token // empty')"
if [ -z "$token" ]; then
    # LinkedIn returns an error object on failure; show it instead of dying blind.
    printf '%s\n' "$resp" | jq . >&2 || printf '%s\n' "$resp" >&2
    die "token exchange failed — check that the redirect URI matches the app config exactly"
fi

printf '%s' "$token" > "$TOKEN_FILE"
chmod 600 "$TOKEN_FILE"
rm -f "$SECRETS_DIR/state"
echo "token saved to $TOKEN_FILE"
