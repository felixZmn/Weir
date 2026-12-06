#!/usr/bin/env bash
# Stand-in for the ko build in hack/release/test. Prints the path of a tiny
# docker image tarball whose content depends on $STUB_BUILD_SALT and the image
# name, so a different salt gives a different digest. Appends the name to
# $STUB_BUILD_LOG so a test can see whether a build ran.
set -euo pipefail

name="${1:?}"
: "${STUB_BUILD_SALT:?}"
dir="$(mktemp -d)"
echo "${name} ${STUB_BUILD_SALT}" >"$dir/payload"
tar -C "$dir" -cf "$dir/layer.tar" payload
out="$(mktemp)"
crane append --oci-empty-base -f "$dir/layer.tar" -t "stub/${name}:stub" -o "$out" >/dev/null 2>&1
rm -rf "$dir"
[[ -z "${STUB_BUILD_LOG:-}" ]] || echo "$name" >>"$STUB_BUILD_LOG"
printf '%s\n' "$out"
