---
title: Install
description: Install atago with go install, Homebrew, the AUR, Scoop, prebuilt binaries for Linux/macOS/Windows, or the setup-atago GitHub Action, and verify what you download.
---

```shell
go install github.com/nao1215/atago@latest
```

On macOS, Homebrew works too:

```shell
brew install --cask nao1215/tap/atago
```

On Arch Linux, install the [`atago-bin`](https://aur.archlinux.org/packages/atago-bin) package from the AUR:

```shell
yay -S atago-bin   # or: paru -S atago-bin
```

On Windows, install it with [Scoop](https://scoop.sh/) from the [nao1215 bucket](https://github.com/nao1215/scoop-bucket):

```shell
scoop bucket add nao1215 https://github.com/nao1215/scoop-bucket
```

```shell
scoop install atago
```

atago 0.17.0 to 0.21.0 had a bucket of the same name in the atago repository. If you added that one, remove it before adding the new one:

```shell
scoop bucket rm nao1215
```

atago is in the [aqua](https://aquaproj.github.io/) standard registry. Add it to your `aqua.yaml`, then install it:

```shell
aqua g -i nao1215/atago
aqua i
```

[mise](https://mise.jdx.dev/) can install it through the same registry with the aqua backend:

```shell
mise use -g aqua:nao1215/atago
```

If your `mise` does not see `nao1215/atago` yet, update `mise` or enable floating registries with `mise settings registry_floating=true`.

The [release page](https://github.com/nao1215/atago/releases) has prebuilt archives for Linux, macOS, and Windows (amd64/arm64; `.tar.gz`, or `.zip` on Windows), plus `.deb`, `.rpm`, and `.apk` packages for Linux. Building from source requires Go 1.26.11 or later.

Runs on Linux, macOS, and Windows (CI tests all three).

In GitHub Actions, [setup-atago](https://github.com/nao1215/setup-atago) installs a released binary; see [Use it in CI](/ci/).

## Verifying release integrity

`checksums.txt` is signed keyless with [cosign](https://github.com/sigstore/cosign) into `checksums.txt.sigstore.json`. Each release archive has an SPDX SBOM attached, and SLSA build provenance, attested via GitHub OIDC, is attached to the release as `multiple.intoto.jsonl`.

```shell
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp 'https://github.com/nao1215/atago/\.github/workflows/release\.yml@refs/tags/.*' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  checksums.txt
sha256sum --check --ignore-missing checksums.txt
```

```shell
gh attestation verify atago_<version>_<os>_<arch>.tar.gz --repo nao1215/atago  # .zip on Windows
```

To verify an archive against the attached provenance without the GitHub CLI, use [slsa-verifier](https://github.com/slsa-framework/slsa-verifier):

```shell
slsa-verifier verify-artifact atago_<version>_<os>_<arch>.tar.gz \
  --provenance-path multiple.intoto.jsonl \
  --source-uri github.com/nao1215/atago \
  --source-tag v<version>
```
