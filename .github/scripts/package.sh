#!/usr/bin/env bash
# Package a single Kikite integration for release.
# Usage: package.sh <integration> <version> <out_dir>
#
# Supported integrations:
#   kikite-ctl | kikite-obs | kikite-waybar | kikite-polybar |
#   kikite-sketchybar | plasma | windows-scripts
set -euo pipefail

INTEGRATION="${1:?integration required}"
VERSION="${2:?version required (e.g. v0.0.1)}"
OUT_DIR="${3:?output directory required}"

mkdir -p "${OUT_DIR}"
OUT_DIR="$(cd "${OUT_DIR}" && pwd)"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "${STAGE_DIR}"' EXIT

zip_dir() {
  local base_dir="$1"
  local src_rel="$2"
  local out_zip="$3"
  if command -v zip >/dev/null 2>&1; then
    (cd "${base_dir}" && zip -rq "${out_zip}" "${src_rel}")
  else
    python3 - "${base_dir}" "${src_rel}" "${out_zip}" <<'PY'
import os, sys, zipfile
base_dir, src_rel, out_zip = sys.argv[1], sys.argv[2], sys.argv[3]
target = os.path.normpath(os.path.join(base_dir, src_rel))
with zipfile.ZipFile(out_zip, "w", compression=zipfile.ZIP_DEFLATED) as zf:
    for root, dirs, files in os.walk(target):
        dirs.sort()
        files.sort()
        for fname in files:
            full = os.path.join(root, fname)
            rel = os.path.relpath(full, base_dir)
            zf.write(full, rel)
PY
  fi
}

build_go_archive() {
  local bin="$1"
  local goos="$2"
  local goarch="$3"
  local readme_src="$4"
  shift 4
  local extra_files=("$@")

  local ext=""
  if [ "${goos}" = "windows" ]; then
    ext=".exe"
  fi

  local name="${bin}-${VERSION}-${goos}-${goarch}"
  local dest="${STAGE_DIR}/${name}"
  rm -rf "${dest}"
  mkdir -p "${dest}"

  echo "Building ${bin}${ext} (${goos}/${goarch}) @ ${VERSION}..."
  CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" go build \
    -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o "${dest}/${bin}${ext}" \
    "./cmd/${bin}"

  if [ -n "${readme_src}" ] && [ -f "${readme_src}" ]; then
    cp "${readme_src}" "${dest}/README.md"
  fi
  for f in "${extra_files[@]}"; do
    if [ -f "${f}" ]; then
      cp "${f}" "${dest}/"
    fi
  done
  if [ -f LICENSE ]; then
    cp LICENSE "${dest}/LICENSE"
  fi

  chmod -R a+rX "${dest}"

  if [ "${goos}" = "windows" ]; then
    zip_dir "${STAGE_DIR}" "${name}" "${OUT_DIR}/${name}.zip"
  else
    tar -czf "${OUT_DIR}/${name}.tar.gz" -C "${STAGE_DIR}" "${name}"
  fi
}

case "${INTEGRATION}" in
  kikite-ctl)
    for pair in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
      build_go_archive kikite-ctl "${pair%/*}" "${pair#*/}" cli/README.md
    done
    ;;

  kikite-obs)
    for pair in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
      build_go_archive kikite-obs "${pair%/*}" "${pair#*/}" obs/README.md
    done
    ;;

  kikite-waybar)
    for arch in amd64 arm64; do
      build_go_archive kikite-waybar linux "${arch}" linux/waybar/README.md linux/waybar/config.jsonc
    done
    ;;

  kikite-polybar)
    for arch in amd64 arm64; do
      build_go_archive kikite-polybar linux "${arch}" linux/polybar/README.md
    done
    ;;

  kikite-sketchybar)
    for arch in amd64 arm64; do
      build_go_archive kikite-sketchybar darwin "${arch}" macos/sketchybar/README.md macos/sketchybar/com.kikite.sketchybar.plist
    done
    ;;

  plasma)
    echo "Packaging KDE Plasma 6 plasmoid @ ${VERSION}..."
    dest="${STAGE_DIR}/plasma"
    mkdir -p "${dest}"
    cp -R plasma/kikite/. "${dest}/"
    if [ -f LICENSE ]; then
      cp LICENSE "${dest}/LICENSE"
    fi
    # Stamp release version into metadata.json (strip leading 'v')
    python3 - "${dest}/metadata.json" "${VERSION#v}" <<'PY'
import json, sys
path, ver = sys.argv[1], sys.argv[2]
with open(path, "r", encoding="utf-8") as f:
    data = json.load(f)
data.setdefault("KPlugin", {})["Version"] = ver
with open(path, "w", encoding="utf-8") as f:
    json.dump(data, f, indent=4)
    f.write("\n")
PY
    chmod -R a+rX "${dest}"
    zip_dir "${dest}" "." "${OUT_DIR}/kikite-plasma-${VERSION}.plasmoid"
    ;;

  windows-scripts)
    echo "Packaging Windows PowerShell & AutoHotkey scripts @ ${VERSION}..."
    name="kikite-windows-scripts-${VERSION}"
    dest="${STAGE_DIR}/${name}"
    mkdir -p "${dest}"
    cp -R windows/powershell "${dest}/powershell"
    cp -R windows/autohotkey "${dest}/autohotkey"
    if [ -f LICENSE ]; then
      cp LICENSE "${dest}/LICENSE"
    fi
    chmod -R a+rX "${dest}"
    zip_dir "${STAGE_DIR}" "${name}" "${OUT_DIR}/${name}.zip"
    ;;

  *)
    echo "Unknown integration: ${INTEGRATION}" >&2
    exit 1
    ;;
esac

# Generate per-integration SHA256SUMS.txt
(
  cd "${OUT_DIR}"
  rm -f SHA256SUMS.txt
  LC_ALL=C sha256sum * > SHA256SUMS.txt
)
ls -lh "${OUT_DIR}"
