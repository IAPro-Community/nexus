#!/usr/bin/env bash
# Builds the transcription program shipped with the Linux packages, from one
# fixed whisper.cpp commit. It runs on any x86-64 with AVX2 (2013 onwards).
# Usage: scripts/build-whisper.sh <output directory>
set -euo pipefail

repository=https://github.com/ggml-org/whisper.cpp
commit=96ec4d9823e9d0211944172da35f9f29134af990 # v1.9.6

out="$(mkdir -p "${1:?usage: build-whisper.sh <output directory>}" && cd "$1" && pwd)"
command -v cmake >/dev/null || { echo "cmake is required to build nexus-whisper" >&2; exit 1; }

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
git -C "$work" init -q source
git -C "$work/source" fetch -q --depth 1 "$repository" "$commit"
git -C "$work/source" checkout -q FETCH_HEAD
test "$(git -C "$work/source" rev-parse HEAD)" = "$commit"

# Static, and with the instruction set spelled out: the build machine must not
# decide what the computers that install the package need.
cmake -S "$work/source" -B "$work/build" \
  -DCMAKE_BUILD_TYPE=Release \
  -DBUILD_SHARED_LIBS=OFF \
  -DWHISPER_BUILD_TESTS=OFF \
  -DGGML_NATIVE=OFF \
  -DGGML_AVX=ON -DGGML_AVX2=ON -DGGML_FMA=ON -DGGML_F16C=ON -DGGML_BMI2=ON \
  -DGGML_OPENMP=OFF
cmake --build "$work/build" --target whisper-server --parallel "$(nproc)"

install -m 0755 "$work/build/bin/whisper-server" "$out/nexus-whisper"
strip "$out/nexus-whisper"
install -m 0644 "$work/source/LICENSE" "$out/whisper.cpp.LICENSE"
echo "built $out/nexus-whisper"
