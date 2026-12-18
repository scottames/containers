#!/usr/bin/env bash

# Install full multimedia codecs and Mesa VA-API drivers from Negativo17
# fedora-multimedia on upstream Fedora Atomic bases. The build-only repo file
# is removed by the Fedora Dagger module after package installation.

set -ouex pipefail

echo "=> Configuring Negativo17 fedora-multimedia codecs and Mesa VA-API"

dnf5 config-manager setopt fedora-multimedia.priority=90

OVERRIDES=(
  intel-gmmlib
  intel-mediasdk
  intel-vpl-gpu-rt
  libheif
  libva
  libva-intel-media-driver
  mesa-dri-drivers
  mesa-filesystem
  mesa-libEGL
  mesa-libGL
  mesa-libgbm
  mesa-va-drivers
  mesa-vulkan-drivers
)

dnf5 -y distro-sync --skip-unavailable --allowerasing "${OVERRIDES[@]}"

dnf5 -y install --allowerasing --skip-unavailable \
  ffmpeg \
  ffmpeg-libs \
  heif-pixbuf-loader \
  intel-vaapi-driver \
  libavcodec \
  libfdk-aac \
  libva-utils \
  pipewire-libs-extra
