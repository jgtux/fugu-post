#!/usr/bin/env bash
# Optional Stage 0 probe: publish an image post (registerUpload → PUT binary → share).
# Usage: ./5-post-image.sh path/to/image.jpg 'caption text'
# Image must be JPEG or PNG (LinkedIn does not accept webp uploads; the Go tool
# will convert webp → png before uploading).
set -euo pipefail
. "$(dirname "$0")/lib.sh"
load_config
[ -n "${LINKEDIN_PERSON_URN:-}" ] || die "LINKEDIN_PERSON_URN not set in config.env"

img="${1:?usage: 5-post-image.sh image.jpg 'caption'}"
caption="${2:?usage: 5-post-image.sh image.jpg 'caption'}"
[ -f "$img" ] || die "no such file: $img"
file "$img" | grep -qiE 'jpeg|png' || die "image must be JPEG or PNG (got: $(file -b "$img"))"

auth="Authorization: Bearer $(access_token)"

# 1. Register the upload: get uploadUrl + asset URN.
reg="$(curl -sS -X POST "https://api.linkedin.com/v2/assets?action=registerUpload" \
    -H "$auth" \
    -H "X-Restli-Protocol-Version: 2.0.0" \
    -H "Content-Type: application/json" \
    -d "$(jq -n --arg owner "$LINKEDIN_PERSON_URN" \
        '{registerUploadRequest: {
            recipes: ["urn:li:digitalmediaRecipe:feedshare-image"],
            owner: $owner,
            serviceRelationships: [
              {relationshipType: "OWNER", identifier: "urn:li:userGeneratedContent"}
            ]}}')")"

upload_url="$(printf '%s' "$reg" | jq -r '.value.uploadMechanism["com.linkedin.digitalmedia.uploading.MediaUploadHttpRequest"].uploadUrl // empty')"
asset="$(printf '%s' "$reg" | jq -r '.value.asset // empty')"
[ -n "$upload_url" ] && [ -n "$asset" ] || { printf '%s' "$reg" | jq . >&2; die "registerUpload failed"; }

# 2. Upload the binary to the returned URL.
http_code="$(curl -sS -o /dev/null -w '%{http_code}' -X PUT \
    --upload-file "$img" -H "$auth" "$upload_url")"
[ "$http_code" = "201" ] || die "binary upload failed with HTTP $http_code"

# 3. Create the image share referencing the asset URN.
payload="$(jq -n \
    --arg author "$LINKEDIN_PERSON_URN" \
    --arg caption "$caption" \
    --arg asset "$asset" \
    --arg visibility "${LINKEDIN_VISIBILITY:-PUBLIC}" \
    '{author: $author,
      lifecycleState: "PUBLISHED",
      specificContent: {
        "com.linkedin.ugc.ShareContent": {
          shareCommentary: {text: $caption},
          shareMediaCategory: "IMAGE",
          media: [{status: "READY", media: $asset}]
        }
      },
      visibility: {"com.linkedin.ugc.MemberNetworkVisibility": $visibility}}')"

headers="$(mktemp)"
curl -sS -X POST https://api.linkedin.com/v2/ugcPosts \
    -H "$auth" \
    -H "X-Restli-Protocol-Version: 2.0.0" \
    -H "Content-Type: application/json" \
    -d "$payload" \
    -D "$headers" -o /tmp/ugcposts-img-resp.json

post_id="$(grep -i '^x-restli-id:' "$headers" | tr -d '\r' | cut -d' ' -f2 || true)"
if [ -n "$post_id" ]; then
    echo "published image post. post id: $post_id"
else
    cat /tmp/ugcposts-img-resp.json | jq . >&2 || cat /tmp/ugcposts-img-resp.json >&2
    die "image share failed — see response above"
fi
