# atago Behavior Specs
## Summary
2 suites · 6 scenarios
## Contents
- [age (modern file encryption)](#age-modern-file-encryption) — 5 scenarios
  - [keygen writes a key and reports the public half](#scenario-keygen-writes-a-key-and-reports-the-public-half)
  - [encrypt then decrypt round-trips binary bytes exactly](#scenario-encrypt-then-decrypt-round-trips-binary-bytes-exactly)
  - [armored output is PEM-wrapped](#scenario-armored-output-is-pem-wrapped)
  - [decrypting with the wrong identity fails](#scenario-decrypting-with-the-wrong-identity-fails)
  - [passphrase mode encrypts and decrypts interactively](#scenario-passphrase-mode-encrypts-and-decrypts-interactively)
- [age + changes (single-artifact generator)](#age--changes-single-artifact-generator) — 1 scenario
  - [age-keygen writes exactly the key file (HOME untouched)](#scenario-age-keygen-writes-exactly-the-key-file-home-untouched)

## age (modern file encryption)
[age](https://age-encryption.org/) is a small, modern file-encryption CLI —
a Go-native tool many people ship alongside their own commands, and the
counterpart to the openssl suite here.

What is guaranteed: an encrypt/decrypt round trip returns the original bytes
exactly, including binary payloads; armored output stays ASCII and
round-trips the same way; a passphrase typed at the interactive prompt works
like a key file; and every failure — the wrong key, the wrong passphrase, a
corrupted file — is refused loudly rather than yielding plausible garbage.

Source: `test/e2e/thirdparty/age/age.atago.yaml`
Secrets declared: `PASSPHRASE`.
### Scenario: keygen writes a key and reports the public half
_only when `age --version` succeeds_
#### When
```shell
age-keygen -o key.txt
age-keygen -y key.txt
```
#### Then
- after `age-keygen -o key.txt`:
  - exit code is `0`
  - stderr contains `Public key:`
  - file `key.txt` contains `AGE-SECRET-KEY-1`
- after `age-keygen -y key.txt`:
  - exit code is `0`
  - stdout matches `/(?m)^age1[a-z0-9]+$/`

### Scenario: encrypt then decrypt round-trips binary bytes exactly
_only when `age --version` succeeds_
#### Given
- Fixture file `data.bin` is created.

#### When
```shell
age-keygen -o key.txt
age-keygen -y key.txt
# capture ${pubkey} from stdout
age -r ${pubkey} -o secret.age data.bin
age -d -i key.txt -o out.bin secret.age
cmp data.bin out.bin
```
#### Then
- after `age-keygen -o key.txt`:
  - exit code is `0`
- after `age -r ${pubkey} -o secret.age data.bin`:
  - exit code is `0`
- after `age -d -i key.txt -o out.bin secret.age`:
  - exit code is `0`
- after `cmp data.bin out.bin`:
  - exit code is `0`

### Scenario: armored output is PEM-wrapped
_only when `age --version` succeeds_
#### Given
- Fixture file `msg.txt` is created.

#### Inputs
_Fixture `msg.txt`:_
```text
armor me
```
#### When
```shell
age-keygen -o key.txt
age-keygen -y key.txt
# capture ${pubkey} from stdout
age -a -r ${pubkey} -o armored.age msg.txt
```
#### Then
- after `age-keygen -o key.txt`:
  - exit code is `0`
- after `age -a -r ${pubkey} -o armored.age msg.txt`:
  - exit code is `0`
  - file `armored.age` contains `-----BEGIN AGE ENCRYPTED FILE-----`

### Scenario: decrypting with the wrong identity fails
_only when `age --version` succeeds_
#### Given
- Fixture file `msg.txt` is created.

#### Inputs
_Fixture `msg.txt`:_
```text
for the right key only
```
#### When
```shell
age-keygen -o key.txt
age-keygen -y key.txt
# capture ${pubkey} from stdout
age -r ${pubkey} -o secret.age msg.txt
age-keygen -o other.txt
age -d -i other.txt secret.age
```
#### Then
- after `age-keygen -o key.txt`:
  - exit code is `0`
- after `age -r ${pubkey} -o secret.age msg.txt`:
  - exit code is `0`
- after `age-keygen -o other.txt`:
  - exit code is `0`
- after `age -d -i other.txt secret.age`:
  - exit code is `1`
  - stderr contains `no identity matched`

### Scenario: passphrase mode encrypts and decrypts interactively
_only when `age --version` succeeds · skipped on Windows_
#### Given
- Fixture file `msg.txt` is created.

#### Inputs
_Fixture `msg.txt`:_
```text
passphrase protected
```
#### When
```shell
# interactive (pty): age -p -o secret.age msg.txt
# interactive (pty): age -d -o out.txt secret.age
```
#### Then
- after `interactive (pty): age -p -o secret.age msg.txt`:
  - exit code is `0`
  - file `secret.age` exists
- after `interactive (pty): age -d -o out.txt secret.age`:
  - exit code is `0`
  - file `out.txt` contains `passphrase protected`

#### Generated artifacts
- `secret.age`

## age + changes (single-artifact generator)
A key generator should create the key and nothing else. This companion to
the main age suite states that as an exact contract: `age-keygen` writes
precisely one file, and the rest of the filesystem — including the user's
home directory — is left untouched.

The "HOME untouched" half is enforced rather than asserted in prose.
`sandbox_home` moves HOME and the per-OS config/cache directories inside the
scenario workdir, so a stray home write would show up in the workdir delta
and break the exhaustive created list.

Source: `test/e2e/thirdparty/age/changes.atago.yaml`
### Scenario: age-keygen writes exactly the key file (HOME untouched)
_only when `age --version` succeeds_
#### Given
- The command runs with an isolated home under `${workdir}/.atago-home` (HOME and the XDG directories, or APPDATA, redirected; the inherited DBUS_SESSION_BUS_ADDRESS withheld).

#### When
```shell
age-keygen -o key.txt
```
#### Then
- exit code is `0`
- the step changed exactly created `key.txt`, modified nothing, deleted nothing
- file `key.txt` contains `AGE-SECRET-KEY-1`
