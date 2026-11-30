#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -eq 0 ]; then
	echo "usage: $0 <package> [<package> ...]" >&2
	exit 64
fi

snapshot_id="${ATAGO_UBUNTU_SNAPSHOT_ID:-20260721T000000Z}"
codename="$(sed -n 's/^VERSION_CODENAME=//p' /etc/os-release)"

# The third-party matrix installs Ubuntu-packaged tools from one immutable
# snapshot so their versions do not drift as the runner image and the apt
# repositories move forward.
#
# The snapshot is the only source apt reads here. The runner image also lists
# the live archive mirror, security.ubuntu.com and packages.microsoft.com, and
# an earlier version of this script fetched all of them on every update even
# though nothing installed from them: security.ubuntu.com refused connections
# for whole runs (sqlite3 failed all three attempts on 2026-11-19) and the
# archive mirror once stalled one `apt-get update` until the job's 20-minute
# timeout canceled it. A private source list keeps those hosts out of the
# install entirely and leaves the runner's own apt configuration untouched.
sources_dir=/etc/apt/atago-snapshot.d
sudo mkdir -p "$sources_dir"
printf 'Types: deb\nURIs: https://snapshot.ubuntu.com/ubuntu/%s\nSuites: %s %s-updates %s-backports %s-security\nComponents: main restricted universe multiverse\nSigned-By: /usr/share/keyrings/ubuntu-archive-keyring.gpg\n' \
	"$snapshot_id" "$codename" "$codename" "$codename" "$codename" |
	sudo tee "$sources_dir/ubuntu-snapshot.sources" >/dev/null

# Fetch only the indexes an install needs. The command-not-found index exists
# to suggest a package for an unknown shell command, and the translations only
# localize package descriptions; nothing here uses either, and every request we
# skip is one the snapshot host cannot fail. snapshot.ubuntu.com once served a
# 500 for dists/noble-updates/universe/cnf/Commands-amd64 and five suites never
# ran. The index target is named CNF (see 50command-not-found).
#
# Acquire::*::Timeout bounds a connection that hangs instead of failing, and
# Acquire::Retries retries a failed fetch with backoff before apt gives up.
apt_options=(
	-o "Dir::Etc::SourceList=/dev/null"
	-o "Dir::Etc::SourceParts=$sources_dir"
	-o "Acquire::IndexTargets::deb::CNF::DefaultEnabled=false"
	-o "Acquire::Languages=none"
	-o "Acquire::Retries=5"
	-o "Acquire::http::Timeout=30"
	-o "Acquire::https::Timeout=30"
	-o "DPkg::Lock::Timeout=60"
)

# ATAGO_APT_CACHE_DIR, when set, holds the package lists and the downloaded
# .deb files instead of apt's own directories, so CI can keep them between runs
# with actions/cache. A snapshot never changes, so lists and packages fetched
# from it once stay correct for as long as the snapshot ID does. On 2026-11-30
# the snapshot host served 80 to 360 KB/s: `apt-get update` alone passed its 90
# second deadline, ffmpeg needed 63 MB of packages, and the leg failed all three
# attempts in three runs in a row. CI saves the directory even when the install
# fails, and apt resumes from the lists, packages and partial files already in
# it, so a slow host only delays the run that finishes filling it. A directory
# marked complete installs without contacting the host at all.
cache_dir="${ATAGO_APT_CACHE_DIR:-}"
if [ -n "$cache_dir" ]; then
	sudo mkdir -p "$cache_dir/lists/partial" "$cache_dir/archives/partial"
	sudo rm -f "$cache_dir/offline-install"
	apt_options+=(
		-o "Dir::State::Lists=$cache_dir/lists"
		-o "Dir::Cache::Archives=$cache_dir/archives"
	)
fi

finish() {
	if [ -n "$cache_dir" ]; then
		sudo touch "$cache_dir/complete"
	fi
	exit 0
}

# --no-download fails rather than fetch when a package is missing from the
# restored directory (a runner image that no longer ships one of its
# dependencies, say). The marker is dropped so a failed fetch below is not
# saved as complete, and the install falls through to the network.
if [ -n "$cache_dir" ] && [ -e "$cache_dir/complete" ]; then
	if sudo apt-get "${apt_options[@]}" install -y --no-install-recommends --no-download "$@"; then
		# Tells CI the directory is unchanged and need not be saved again.
		sudo touch "$cache_dir/offline-install"
		finish
	fi
	sudo rm -f "$cache_dir/complete"
	echo "atago: the cached snapshot packages could not install '$*'; fetching from the snapshot" >&2
fi

# The snapshot host still 5xxes under load, so the whole update + download is
# retried as well. Each network phase also has a deadline: a transfer that
# trickles along never trips the connection timeout, and without a deadline it
# holds the step until the job timeout. Packages are unpacked only after every
# file is on disk, so a deadline never interrupts dpkg. A healthy run updates
# and downloads in about ten seconds each. Three attempts at 90 + 150 seconds
# plus the 10-second kill grace and the 15 + 30 second waits come to 825
# seconds, which leaves the install room inside the step's 15-minute timeout.
#
# `apt-get update` alone exits 0 when some indexes fail ("Some index files
# failed to download. They have been ignored"), and an install against that
# partial package list then fails with "has no installation candidate" however
# often it is retried. --error-on=any makes a partial update a failure, and the
# retry repeats the update rather than the install alone.
#
# Lists that one update fetched in full are marked, and a cached directory that
# carries the mark skips the update: the snapshot cannot change under them, and
# re-checking every index against a slow host spent a whole 90 second deadline
# that the package download needed.
fetch_once() {
	if [ -z "$cache_dir" ] || [ ! -e "$cache_dir/lists-complete" ]; then
		sudo timeout --kill-after=10 90 apt-get "${apt_options[@]}" update --error-on=any || return 1
		if [ -n "$cache_dir" ]; then
			sudo touch "$cache_dir/lists-complete"
		fi
	fi
	sudo timeout --kill-after=10 150 apt-get "${apt_options[@]}" install -y --no-install-recommends --download-only "$@"
}

for attempt in 1 2 3; do
	if fetch_once "$@"; then
		sudo apt-get "${apt_options[@]}" install -y --no-install-recommends "$@"
		finish
	fi
	if [ "$attempt" -lt 3 ]; then
		echo "atago: apt update + download of '$*' failed or passed its deadline (attempt $attempt/3); retrying in $((attempt * 15))s" >&2
		sleep $((attempt * 15))
	fi
done
echo "atago: apt update + download of '$*' failed three times against snapshot $snapshot_id" >&2
exit 1
