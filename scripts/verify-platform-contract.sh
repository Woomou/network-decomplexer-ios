#!/usr/bin/env bash
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
project="${root}/NetBird.xcodeproj/project.pbxproj"

grep -q 'PRODUCT_BUNDLE_IDENTIFIER = com.re8ch.networkdecomplexer;' "${project}"
grep -q 'PRODUCT_BUNDLE_IDENTIFIER = com.re8ch.networkdecomplexer.tunnel;' "${project}"
grep -q 'SUPPORTED_PLATFORMS = "iphoneos iphonesimulator macosx";' "${project}"
grep -q 'SUPPORTS_MACCATALYST = YES;' "${project}"
grep -q 'MACOSX_DEPLOYMENT_TARGET = 15.0;' "${project}"
grep -q 'IPHONEOS_DEPLOYMENT_TARGET = 18.0;' "${project}"

swift test --package-path "${root}/Packages/DecomplexerPolicy"
(cd "${root}/mobile-core" && go test ./... && go vet ./...)

echo "Network Decomplexer iOS/macOS platform contract passed."
