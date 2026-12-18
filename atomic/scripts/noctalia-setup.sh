#!/usr/bin/env bash

# Verify the Noctalia lock screen PAM service, enable greetd with
# noctalia-greeter, and ensure gnome-keyring unlock is wired into greetd's PAM
# stack.

set -ouex pipefail

echo "=> Configuring Noctalia greeter and PAM integration"

rpm -ql noctalia | grep -Fx /usr/lib/pam.d/noctalia
grep -Fq 'command = "/usr/bin/noctalia-greeter-session"' /etc/greetd/config.toml

systemctl enable greetd.service

# Fedora 44 ships greetd's PAM config under /etc/pam.d, while Fedora 45 moved
# vendor PAM configs to /usr/lib/pam.d.
if [[ -f /etc/pam.d/greetd ]]; then
  GREETD_PAM="/etc/pam.d/greetd"
elif [[ -f /usr/lib/pam.d/greetd ]]; then
  GREETD_PAM="/usr/lib/pam.d/greetd"
else
  echo "Expected /etc/pam.d/greetd or /usr/lib/pam.d/greetd to exist after installing greetd" >&2
  exit 1
fi

if ! grep -Eq 'pam_gnome_keyring\.so' "${GREETD_PAM}"; then
  tmp_pam="$(mktemp)"
  awk '
    /^-?auth[[:space:]]+(substack|include)[[:space:]]+system-auth/ {
      print
      print "-auth       optional     pam_gnome_keyring.so"
      auth_added = 1
      next
    }
    /^-?session[[:space:]]+(substack|include)[[:space:]]+system-auth/ {
      print
      print "-session    optional     pam_gnome_keyring.so auto_start"
      session_added = 1
      next
    }
    { print }
    END {
      if (!auth_added) {
        print "-auth       optional     pam_gnome_keyring.so"
      }
      if (!session_added) {
        print "-session    optional     pam_gnome_keyring.so auto_start"
      }
    }
  ' "${GREETD_PAM}" > "${tmp_pam}"
  # Write overrides to /etc/pam.d instead of modifying /usr/lib/pam.d in place.
  install -D -m 0644 "${tmp_pam}" /etc/pam.d/greetd
  rm -f "${tmp_pam}"
  GREETD_PAM="/etc/pam.d/greetd"
fi

grep -Eq '^-?auth[[:space:]]+optional[[:space:]]+pam_gnome_keyring\.so' "${GREETD_PAM}"
grep -Eq '^-?session[[:space:]]+optional[[:space:]]+pam_gnome_keyring\.so[[:space:]]+auto_start' "${GREETD_PAM}"
