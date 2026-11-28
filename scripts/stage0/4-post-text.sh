#!/usr/bin/env bash
# Step 4/4: publish a test text post via ugcPosts.
# Usage: ./4-post-text.sh 'Hello from fugu-post stage 0'
# Exit criteria for Stage 0: this post is visible on your profile.
set -euo pipefail
. "$(dirname "$0")/lib.sh"
load_config
[ -n "${LINKEDIN_PERSON_URN:-}" ] || die "LINKEDIN_PERSON_URN not set in config.env (run 3-userinfo.sh first)"

text="${1:?usage: 4-post-text.sh 'text'}"
visibility="${LINKEDIN_VISIBILITY:-PUBLIC}"

payload="$(jq -n \
    --arg author "$LINKEDIN_PERSON_URN" \
    --arg text "$text" \
    --arg visibility "$visibility" \
    '{author: $author,
      lifecycleState: "PUBLISHED",
      specificContent: {
        "com.linkedin.ugc.ShareContent": {
          shareCommentary: {text: $text},
          shareMediaCategory: "NONE"
        }
      },
      visibility: {"com.linkedin.ugc.MemberNetworkVisibility": $visibility}}')"

headers="$(mktemp)"
curl -sS -X POST https://api.linkedin.com/v2/ugcPosts \
    -H "Authorization: Bearer $(access_token)" \
    -H "X-Restli-Protocol-Version: 2.0.0" \
    -H "Content-Type: application/json" \
    -d "$payload" \
    -D "$headers" -o /tmp/ugcposts-resp.json

post_id="$(grep -i '^x-restli-id:' "$headers" | tr -d '\r' | cut -d' ' -f2 || true)"
if [ -n "$post_id" ]; then
    echo "published. post id: $post_id"
else
    cat /tmp/ugcposts-resp.json | jq . >&2 || cat /tmp/ugcposts-resp.json >&2
    die "post failed — see response above (403 usually means w_member_social product not enabled)"
fi
