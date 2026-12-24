# Fedora Atomic

A custom Fedora Atomic container image dagger module heavily customized for my
personal use.

> [!NOTE] Interested in making your own? Create an issue, we can work together
> to build a proper template.

Dagger is used to build and publish the image. The heavy lifting behind Fedora
Atomic images is done by the Fedora and Universal Blue communities.

- [Fedora Atomic](https://fedoraproject.org/atomic-desktops/)
- [Universal Blue](https://universal-blue.org)

## Variants

- `atomic-silverblue-main`
  - Silverblue desktop (Universal Blue base)
- `atomic-niri-main`
  - GDM offers Noctalia on Umbriel, Niri and GNOME on Universal Blue Silverblue.
- `atomic-noctalia-main`
  - Slim Noctalia desktop (Umbriel, Noctalia shell, Luciole, `greetd` + `noctalia-greeter`) built directly on `quay.io/fedora-ostree-desktops/base-atomic`

Both Noctalia profiles use the COPR shell for lock-screen PAM support.
`noctalia-desktop` pulls in Umbriel, Luciole, the Umbriel and GTK portals,
Ghostty and `noctalia-greeter`. The greeter requires `greetd`, which the
image enables only on the slim profile.

Apply the [dotfiles](https://github.com/scottames/dots) before using Niri.
They start Noctalia in Niri and configure lock, idle, suspend, notifications,
clipboard, launcher, wallpaper and session actions. GNOME uses its own shell.
Niri RPM recommendations can still install Fuzzel, Waybar and swaylock.
The image does not start them.

## Usage

See the [GitHub Actions workflow](../.github/workflows/atomic.yaml) or
[`justfile`](justfile) for examples.

Useful commands:

```bash
just                         # print just recipes
dagger call -m atomic --help # print help for atomic Dagger module
```

## Install and Rebase

1. [Install Fedora Atomic](https://docs.fedoraproject.org/en-US/fedora-silverblue/installation/)
2. Configure trust **before** the first signed rebase or a change of image
   name. Run this from a trusted checkout with `jq` installed. Review any
   local policy changes first. This rejects unlisted system registry pulls.

   ```bash
   set -e
   IMAGE=atomic-noctalia-main
   TAG=45
   repo=ghcr.io/scottames/$IMAGE
   key=/etc/pki/containers/$IMAGE.pub
   policy=/etc/containers/policy.json
   source=$policy
   test -f "$source" || source=/usr/share/containers/policy.json
   tmp=$(mktemp)
   jq --arg repo "$repo" --arg key "$key" '
     .default = [{type:"reject"}] |
     del(.transports.docker[""]) |
     .transports.docker[$repo] = [{type:"sigstoreSigned", keyPath:$key,
       signedIdentity:{type:"matchRepository"}}]' "$source" > "$tmp"
   sudo install -Dm644 cosign.pub "$key"
   printf 'docker:\n  %s:\n    use-sigstore-attachments: true\n' "$repo" |
     sudo install -Dm644 /dev/stdin "/etc/containers/registries.d/$IMAGE.yaml"
   sudo install -Dm644 "$tmp" "$policy"
   rm "$tmp"
   ```

3. Rebase after the published digest passes verification. Check the pending
   signed origin and digest before rebooting. Local `/etc` edits can persist.

   ```bash
   rpm-ostree status
   sudo rpm-ostree rebase "ostree-image-signed:docker://$repo:$TAG"
   rpm-ostree status
   ```

### Rootless Podman and Distrobox

To allow ordinary unsigned registry pulls for your user, copy the system
rules with a Docker fallback. A user policy replaces the system policy for
rootless pulls. Refresh it after system trust changes. If you already have
a user policy, merge your rules instead.

```bash
dir=${XDG_CONFIG_HOME:-$HOME/.config}/containers
mkdir -p "$dir"
(set -C; jq '.transports.docker[""] = [{type:"insecureAcceptAnything"}]' \
  /etc/containers/policy.json > "$dir/policy.json")
```
