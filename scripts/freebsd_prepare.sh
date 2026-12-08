#!/bin/sh
# Prepares the FreeBSD VM of .github/workflows/freebsd.yml: installs the
# packages and downloads the Go toolchain and modules, so everything that needs
# the network happens here. The workflow retries the step that runs this script
# (and boots the VM) when it fails, and runs the tests in later steps that are
# never retried, so a retry can hide a mirror outage but never a failing test.
#
# It runs as root in the repository checkout inside the VM.
set -eu

# The VM image's reported OSVERSION can be ahead of the package repository's
# expectation; let pkg proceed instead of bailing out with "Unable to update
# repository FreeBSD".
export IGNORE_OSVERSION=yes
# Refresh the catalogue and upgrade the preinstalled ports packages before
# installing anything, so shared libraries match what the new packages link
# against: tornago's FreeBSD job once failed with "version PCRE2_10.47 required
# by git not defined" because only git came from the newer package set.
# Only the ports repository: on 15.x the base system is packages too, and
# upgrading it took about five minutes and replaced the kernel of a VM that is
# not rebooted, so the tests would run on a userland newer than the kernel.
pkg update -f
pkg upgrade -y -r FreeBSD-ports
# git because the checkout's .git directory is synced into the VM, and go build
# stamps the binary with its VCS state by running git.
pkg install -y go git
# The synced files keep the runner's owner, and git refuses a repository owned
# by another user unless it is marked safe; root runs everything here.
git config --global --add safe.directory "$PWD"

# go.mod's go line can be newer than the packaged Go. The go command then
# downloads the toolchain go.mod asks for (GOTOOLCHAIN=auto), which is a
# network step and belongs here.
go mod download
go version
freebsd-version
sysctl -n hw.ncpu hw.physmem
