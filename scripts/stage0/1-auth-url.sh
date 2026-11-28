#!/usr/bin/env bash
# Step 1/4: print the OAuth authorization URL.
# Open it in a browser, sign in as yourself, approve.
# LinkedIn redirects to $LINKEDIN_REDIRECT_URI; the page will fail to load
# (nothing listens there) — that is expected. Copy the FULL URL from the
# address bar and pass it to 2-exchange.sh.
set -euo pipefail
. "$(dirname "$0")/lib.sh"
load_config
secrets_dir

# Random state to bind the browser redirect to this run (checked in step 2).
state="$(openssl rand -hex 16 2>/dev/null \
    || head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')"
printf '%s' "$state" > "$SECRETS_DIR/state"
chmod 600 "$SECRETS_DIR/state"

enc() { jq -rn --arg v "$1" '$v | @uri'; }

cat <<EOF
Open this URL in your browser:

https://www.linkedin.com/oauth/v2/authorization?response_type=code&client_id=$(enc "$LINKEDIN_CLIENT_ID")&redirect_uri=$(enc "$LINKEDIN_REDIRECT_URI")&state=$state&scope=$(enc "openid profile w_member_social")

After approving, LinkedIn redirects to $LINKEDIN_REDIRECT_URI?code=...&state=...
The page won't load — copy the full URL from the address bar and run:

  ./2-exchange.sh '<full redirect URL>'
EOF
