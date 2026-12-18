#!/usr/bin/env bash
# Run on the Mac with the Aliyun-server SSH alias. No server key in CI.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(python3 -c 'import json;print(json.load(open("mygo.json"))["version"])')
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 2
host=Aliyun-server
stage=$(mktemp -d)
incoming=
cleanup() {
  rm -rf "$stage"
  if [[ $incoming =~ ^/var/www/yoho-blog/\.dida\.[[:alnum:]]+$ ]]; then
    ssh "$host" "rm -rf -- $incoming"
  fi
}
trap cleanup EXIT
case "${1:-}" in
  --check) src=${2:?Specify local darwin-arm64 directory} ;;
  --publish)
    repo=Yohoia/DiDa-todo
    [[ $(gh release view -R "$repo" --json tagName -q .tagName) == "v$version" ]] || {
      echo "Publish v$version as the latest stable GitHub release first." >&2
      exit 1
    }
    src="$stage/assets"
    gh release download "v$version" -R "$repo" -D "$src" -p '*.dmg' -p '*.tar.gz' -p '*.delta' -p 'update-darwin-arm64.json' -p SHA256SUMS
    (cd "$src"; shasum -a 256 --ignore-missing -c SHA256SUMS)
    ;;
  *) echo "Usage: $0 --check build/check/darwin-arm64 | --publish" >&2; exit 2 ;;
esac
out="$stage/out"
mkdir "$out"
cp "$src/dida-$version-arm64.dmg" "$out/dida-arm64.dmg"
cp "$src/update-darwin-arm64.json" "$out/"
python3 - "$src" "$out" "$version" <<'PY'
import json, pathlib, re, shutil, sys
src, out = map(pathlib.Path, sys.argv[1:3])
version = sys.argv[3]
m = json.loads((out/'update-darwin-arm64.json').read_text())
prefix = f'https://github.com/Yohoia/DiDa-todo/releases/download/v{version}/'
if m['version'] != version or m['url'] != prefix+f'dida-{version}-darwin-arm64.tar.gz':
    sys.exit('Unexpected release')
for item in [m, *m.get('deltas', [])]:
    name = item['url'].split('/')[-1]
    if item['url'] != prefix+name or not re.fullmatch(r'dida-[\w.-]+\.(tar\.gz|delta)', name):
        sys.exit('Bad asset URL')
    if not item['signature'] or (src/name).stat().st_size != item['size']:
        sys.exit('Invalid update asset')
    shutil.copyfile(src/name,out/name)
PY
(cd "$out"; shasum -a 256 ./* > SHA256SUMS; chmod 644 ./*)
incoming=$(ssh "$host" 'mktemp -d /var/www/yoho-blog/.dida.XXXXXXXX')
[[ $incoming =~ ^/var/www/yoho-blog/\.dida\.[[:alnum:]]+$ ]] || exit 1
scp "$out"/* "$host:$incoming/"
ssh "$host" bash -s -- "$incoming" "$version" "$1" <<'REMOTE'
set -euo pipefail
cd "$1"
sha256sum -c SHA256SUMS
[[ $3 == --publish ]] || exit 0
root=/var/www/yoho-blog/downloads/dida
exec 9>"$root/.publish.lock"
flock 9
current=$(readlink "$root/latest")
[[ $(printf '%s\n' "$current" "$2" | sort -V | tail -1) == "$2" ]] || exit 1
if [[ -d $root/$2 ]]; then
  cmp SHA256SUMS "$root/$2/SHA256SUMS"
  (cd "$root/$2"; sha256sum -c SHA256SUMS)
else
  chmod 755 "$1"
  mv -T "$1" "$root/$2"
fi
cd "$root"
ln -s "$2" ".latest-$$"
mv -Tf ".latest-$$" latest
REMOTE
if [[ $1 == --publish ]]; then
  curl -fsS https://yohoia.cn/downloads/dida/latest/SHA256SUMS | cmp - "$out/SHA256SUMS"
fi
