#!/usr/bin/env bash
set -euo pipefail

repo=$1
digest=$2
[[ $digest =~ ^sha256:[0-9a-f]{64}$ ]]
ref="docker://$repo@$digest"
policy=/etc/containers/policy.json
key="/etc/pki/containers/${repo##*/}.pub"
cmp /trusted.pub "$key"
jq -e --arg repo "$repo" --arg key "$key" '
  .default == [{"type":"reject"}] and
  .transports.docker[""] == null and
  .transports.docker[$repo] == [{
    type:"sigstoreSigned", keyPath:$key, signedIdentity:{type:"matchRepository"}
  }]' "$policy"

echo "Verifying $ref with $(skopeo --version)"
skopeo inspect --raw "docker://$repo:sha256-${digest#sha256:}.sig" |
  jq -e 'any(.layers[]; .mediaType == "application/vnd.dev.cosign.simplesigning.v1+json")'

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 |
  openssl pkey -pubout -out "$tmp/wrong.pub"
jq --arg repo "$repo" --arg key "$tmp/wrong.pub" \
  '.transports.docker[$repo][0].keyPath = $key' "$policy" > "$tmp/policy.json"
if skopeo --policy "$tmp/policy.json" copy "$ref" "dir:$tmp/bad" 2>"$tmp/error"; then
  echo "Unexpected success with an unrelated key" >&2
  exit 1
fi
cat "$tmp/error" >&2
grep -q 'cryptographic signature verification failed' "$tmp/error"
skopeo --policy "$policy" copy "$ref" "dir:$tmp/image"
