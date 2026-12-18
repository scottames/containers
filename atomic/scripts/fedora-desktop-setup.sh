#!/usr/bin/env bash

# Configure Flathub, staged rpm-ostree updates, and Flatpak update timers on
# upstream Fedora Atomic bases.

set -ouex pipefail

echo "=> Configuring Flathub and automatic update timers"

mkdir -p /etc/flatpak/remotes.d
curl \
  --fail \
  --show-error \
  --location \
  --retry 5 \
  --retry-all-errors \
  --connect-timeout 15 \
  --max-time 60 \
  https://dl.flathub.org/repo/flathub.flatpakrepo \
  -o /etc/flatpak/remotes.d/flathub.flatpakrepo

for pkg in fedora-flathub-remote fedora-third-party; do
  if rpm -q "${pkg}" >/dev/null 2>&1; then
    dnf5 -y remove "${pkg}"
  fi
done

if [[ -e /usr/lib/systemd/system/flatpak-add-fedora-repos.service ]]; then
  systemctl mask flatpak-add-fedora-repos.service
fi

systemctl enable rpm-ostreed-automatic.timer
systemctl enable flatpak-system-update.timer
systemctl --global enable flatpak-user-update.timer

dnf5 clean all
rm -rf /var/cache/libdnf5 /var/log/dnf5.log
