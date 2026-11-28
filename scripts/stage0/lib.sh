#!/usr/bin/env bash
# Shared helpers for the Stage 0 probe scripts.
# These scripts are throwaway API probes: they exist to prove OAuth + posting
# works before any Go code is written. Deliberately dependency-light: bash,
# curl, jq only.

# Everything is relative to the repo root (parent of scripts/).
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SECRETS_DIR="$ROOT/.secrets"
TOKEN_FILE="$SECRETS_DIR/access-token"

die() { echo "error: $*" >&2; exit 1; }

# Load config.env from the repo root (or $FUGUPOST_CONFIG).
load_config() {
    local cfg="${FUGUPOST_CONFIG:-$ROOT/config.env}"
    [ -f "$cfg" ] || die "config not found: $cfg (copy config.example.env to config.env and fill it in)"
    # shellcheck disable=SC1090
    . "$cfg"
    for v in LINKEDIN_CLIENT_ID LINKEDIN_CLIENT_SECRET LINKEDIN_REDIRECT_URI; do
        [ -n "${!v:-}" ] || die "$v is not set in $cfg"
    done
}

# Read the saved access token; die with a hint if missing/expired.
access_token() {
    [ -f "$TOKEN_FILE" ] || die "no access token — run 2-exchange.sh first"
    cat "$TOKEN_FILE"
}

# Ensure .secrets exists with tight permissions.
secrets_dir() {
    mkdir -p "$SECRETS_DIR"
    chmod 700 "$SECRETS_DIR"
}
