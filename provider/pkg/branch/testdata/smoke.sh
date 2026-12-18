#!/usr/bin/env bash
# Build a private SDK and plugin, then run all Pulumi commands in an isolated local stack.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin" "$work/demo" "$work/home"
cp "$here"/{index.ts,preview.ts,package.json,tsconfig.json,Pulumi.yaml,server.cjs} "$work/demo/"
cp -R "$root/sdk/nodejs" "$work/sdk"
version=4.0.1-branch.0
(
  cd "$root/provider"
  VERSION="$version" go generate cmd/pulumi-resource-alicloud/main.go
  go build -ldflags "-X github.com/pulumi/pulumi-alicloud/provider/v4/pkg/version.Version=$version" \
    -o "$work/bin/pulumi-resource-alicloud" ./cmd/pulumi-resource-alicloud
)
cd "$work/demo"
npm install --ignore-scripts --no-audit --no-fund --prefer-offline
ln -s "$work/demo/node_modules" "$work/sdk/node_modules"
sdk=node_modules/@pulumi/alicloud
NODE_OPTIONS=--max-old-space-size=8192 node_modules/.bin/tsc -p ../sdk --outDir "$sdk"
node -e 'const p=require("../sdk/package.json"); p.version=p.pulumi.version=process.argv[1];console.log(JSON.stringify(p))' "$version" > "$sdk/package.json"
node_modules/.bin/tsc --noEmit
env -i PATH="$PATH" HOME="$work/home" TMPDIR="$work" HTTP_PROXY=http://127.0.0.1:1 HTTPS_PROXY=http://127.0.0.1:1 NO_PROXY=127.0.0.1,localhost bash "$here/run.sh"
