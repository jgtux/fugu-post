#!/usr/bin/env bash
# Step 3/4: fetch your identity (person URN) via OpenID Connect /userinfo.
# Prints the URN to put into LINKEDIN_PERSON_URN in config.env.
set -euo pipefail
. "$(dirname "$0")/lib.sh"
load_config

resp="$(curl -sS https://api.linkedin.com/v2/userinfo \
    -H "Authorization: Bearer $(access_token)")"

sub="$(printf '%s' "$resp" | jq -r '.sub // empty')"
if [ -z "$sub" ]; then
    printf '%s\n' "$resp" | jq . >&2 || printf '%s\n' "$resp" >&2
    die "userinfo failed — token may be missing the openid/profile scopes"
fi

echo "name:    $(printf '%s' "$resp" | jq -r '.name')"
echo
echo "Add this to config.env:"
echo "  LINKEDIN_PERSON_URN=\"urn:li:person:$sub\""
