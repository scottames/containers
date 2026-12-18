#!/usr/bin/env bash

# Verify the Noctalia lock screen PAM service, enable greetd with
# noctalia-greeter, and hook gnome-keyring unlock into greetd's PAM stack.

set -ouex pipefail

echo "=> Configuring Noctalia greeter and PAM integration"

rpm -ql noctalia | grep -Fx /usr/lib/pam.d/noctalia
grep -Fq 'command = "/usr/bin/noctalia-greeter-session"' /etc/greetd/config.toml

systemctl enable greetd.service

GREETD_PAM="/etc/pam.d/greetd"
if [[ ! -f "${GREETD_PAM}" ]]; then
  echo "Expected ${GREETD_PAM} to exist after installing greetd" >&2
  exit 1
fi

if ! grep -Eq 'pam_gnome_keyring\.so' "${GREETD_PAM}"; then
  tmp_pam="$(mktemp)"
  awk '
    /^auth[[:space:]]+(substack|include)[[:space:]]+system-auth/ {
      print
      print "auth       optional     pam_gnome_keyring.so"
      auth_added = 1
      next
    }
    /^session[[:space:]]+(substack|include)[[:space:]]+system-auth/ {
      print
      print "session    optional     pam_gnome_keyring.so auto_start"
      session_added = 1
      next
    }
    { print }
    END {
      if (!auth_added) {
        print "auth       optional     pam_gnome_keyring.so"
      }
      if (!session_added) {
        print "session    optional     pam_gnome_keyring.so auto_start"
      }
    }
  ' "${GREETD_PAM}" > "${tmp_pam}"
  install -m 0644 "${tmp_pam}" "${GREETD_PAM}"
  rm -f "${tmp_pam}"
fi

grep -Eq '^auth[[:space:]]+optional[[:space:]]+pam_gnome_keyring\.so' "${GREETD_PAM}"
grep -Eq '^session[[:space:]]+optional[[:space:]]+pam_gnome_keyring\.so[[:space:]]+auto_start' "${GREETD_PAM}"
