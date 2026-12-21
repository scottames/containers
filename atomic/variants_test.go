package main

import (
	"slices"
	"strings"
	"testing"
)

func strPtr(s string) *string {
	return &s
}

func TestResolveBaseImage(t *testing.T) {
	t.Run("silverblue on ublue", func(t *testing.T) {
		got := resolveBaseImage("ghcr.io", "ublue-os", Silverblue, strPtr(Main))
		want := baseImageSpec{
			Registry: "ghcr.io",
			Org:      "ublue-os",
			Variant:  Silverblue,
			Suffix:   Main,
		}
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		if !got.isUblue() {
			t.Fatalf("expected ublue base")
		}
	})

	t.Run("niri maps to silverblue on ublue", func(t *testing.T) {
		got := resolveBaseImage("ghcr.io", "ublue-os", Niri, strPtr(Main))
		if got.Variant != Silverblue || got.Org != "ublue-os" || got.Suffix != Main {
			t.Fatalf("unexpected base spec: %+v", got)
		}
	})

	t.Run("silverblue switched to upstream fedora omits ublue suffix", func(t *testing.T) {
		got := resolveBaseImage(FedoraAtomicRegistry, FedoraAtomicOrg, Silverblue, strPtr(Main))
		if got.isUblue() {
			t.Fatalf("expected non-ublue base")
		}
		if got.Registry != FedoraAtomicRegistry || got.Org != FedoraAtomicOrg || got.Variant != Silverblue || got.Suffix != "" {
			t.Fatalf("unexpected base spec: %+v", got)
		}
	})

	t.Run("noctalia resolves to upstream fedora base-atomic without suffix", func(t *testing.T) {
		got := resolveBaseImage("ghcr.io", "ublue-os", Noctalia, strPtr(Main))
		want := baseImageSpec{
			Registry: FedoraAtomicRegistry,
			Org:      FedoraAtomicOrg,
			Variant:  BaseAtomic,
			Suffix:   "",
		}
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		if got.isUblue() {
			t.Fatalf("expected non-ublue base for noctalia")
		}
	})
}

func TestOverlayDirectoriesFor(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	fedoraSbBase := baseImageSpec{Registry: FedoraAtomicRegistry, Org: FedoraAtomicOrg, Variant: Silverblue}
	noctaliaBase := resolveBaseImage("ghcr.io", "ublue-os", Noctalia, strPtr(Main))

	t.Run("ublue silverblue gets common, gdm, and ublue", func(t *testing.T) {
		got := overlayDirectoriesFor(Silverblue, ublueBase)
		want := []overlayDir{
			{Source: "atomic/files/common/etc", Destination: "/etc"},
			{Source: "atomic/files/gdm/etc", Destination: "/etc"},
			{Source: "atomic/files/ublue/usr", Destination: "/usr"},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("upstream fedora silverblue keeps gdm, drops ublue, adds fedora-desktop", func(t *testing.T) {
		got := overlayDirectoriesFor(Silverblue, fedoraSbBase)
		want := []overlayDir{
			{Source: "atomic/files/common/etc", Destination: "/etc"},
			{Source: "atomic/files/gdm/etc", Destination: "/etc"},
			{Source: "atomic/files/fedora-desktop/etc", Destination: "/etc"},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("noctalia drops gdm and ublue and includes fedora-desktop and noctalia", func(t *testing.T) {
		got := overlayDirectoriesFor(Noctalia, noctaliaBase)
		want := []overlayDir{
			{Source: "atomic/files/common/etc", Destination: "/etc"},
			{Source: "atomic/files/fedora-desktop/etc", Destination: "/etc"},
			{Source: "atomic/files/noctalia/etc", Destination: "/etc"},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})
}

func TestScriptsForVariantAndBase(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	noctaliaBase := resolveBaseImage("ghcr.io", "ublue-os", Noctalia, strPtr(Main))

	if pre := prePackageScriptsFor(ublueBase); len(pre) != 0 {
		t.Fatalf("expected no pre scripts for ublue, got %v", pre)
	}
	if pre := prePackageScriptsFor(noctaliaBase); !slices.Equal(pre, []string{"fedora-multimedia.sh"}) {
		t.Fatalf("unexpected pre scripts for noctalia: %v", pre)
	}

	sbPost := postPackageScriptsFor(Silverblue, ublueBase)
	if slices.Contains(sbPost, "fedora-desktop-setup.sh") || slices.Contains(sbPost, "noctalia-setup.sh") || slices.Contains(sbPost, "Zed.sh") {
		t.Fatalf("unexpected post scripts for ublue silverblue: %v", sbPost)
	}

	noctaliaPost := postPackageScriptsFor(Noctalia, noctaliaBase)
	if !slices.Contains(noctaliaPost, "noctalia-setup.sh") {
		t.Fatalf("noctalia should run noctalia-setup.sh: %v", noctaliaPost)
	}
	if noctaliaPost[len(noctaliaPost)-1] != "fedora-desktop-setup.sh" {
		t.Fatalf("expected fedora-desktop-setup.sh to run last for cache cleanup: %v", noctaliaPost)
	}
}

func TestBuildReposFor(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	noctaliaBase := resolveBaseImage("ghcr.io", "ublue-os", Noctalia, strPtr(Main))

	sbRepos := buildReposFor(Silverblue, ublueBase, "45")
	niriRepos := buildReposFor(Niri, ublueBase, "45")
	noctaliaRepos := buildReposFor(Noctalia, noctaliaBase, "45")

	for _, r := range sbRepos {
		if strings.Contains(r, "FEDORA_MAJOR_VERSION") {
			t.Fatalf("unexpanded version placeholder in %s", r)
		}
		if strings.Contains(r, "negativo17.org") || strings.Contains(r, "scottames/noctalia") {
			t.Fatalf("ublue silverblue should not add multimedia or noctalia repo: %s", r)
		}
	}

	if !slices.ContainsFunc(sbRepos, func(r string) bool { return strings.Contains(r, "scottames/vicinae/repo/fedora-45/") }) {
		t.Fatalf("expected vicinae repo in silverblue build repos: %v", sbRepos)
	}
	if !slices.ContainsFunc(niriRepos, func(r string) bool { return strings.Contains(r, "yalter/niri/repo/fedora-45/") }) {
		t.Fatalf("expected niri repo in niri build repos: %v", niriRepos)
	}
	if !slices.ContainsFunc(niriRepos, func(r string) bool { return strings.Contains(r, "scottames/vicinae/repo/fedora-45/") }) {
		t.Fatalf("expected vicinae repo in niri build repos: %v", niriRepos)
	}
	for _, r := range append(append([]string{}, sbRepos...), niriRepos...) {
		if strings.Contains(r, "scottames/voxtype") {
			t.Fatalf("voxtype repo should be removed: %s", r)
		}
	}

	if !slices.Contains(noctaliaRepos, fedoraMultimediaRepo) {
		t.Fatalf("expected negativo17 multimedia repo for noctalia: %v", noctaliaRepos)
	}
	if !slices.ContainsFunc(noctaliaRepos, func(r string) bool { return strings.Contains(r, "scottames/noctalia/repo/fedora-45/") }) {
		t.Fatalf("expected noctalia copr repo for noctalia: %v", noctaliaRepos)
	}
	if !slices.ContainsFunc(noctaliaRepos, func(r string) bool { return strings.Contains(r, "scottames/monstar/repo/fedora-45/") }) {
		t.Fatalf("expected monstar copr repo for noctalia: %v", noctaliaRepos)
	}
	for _, r := range noctaliaRepos {
		for _, forbidden := range []string{"yalter/niri", "scottames/hypr", "scottames/awww", "tofik/nwg-shell", "scottames/vicinae", "scottames/voxtype"} {
			if strings.Contains(r, forbidden) {
				t.Fatalf("noctalia should not include repo %s", r)
			}
		}
	}
}

func TestSelectPackages(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	noctaliaBase := resolveBaseImage("ghcr.io", "ublue-os", Noctalia, strPtr(Main))

	sb45 := selectPackages(packagesInstalled, Silverblue, ublueBase, strPtr(Main), "45")
	if slices.Contains(sb45, "niri") || slices.Contains(sb45, "noctalia-desktop") || slices.Contains(sb45, "distrobox") || slices.Contains(sb45, "voxtype") {
		t.Fatalf("unexpected packages in ublue silverblue 45")
	}
	if !slices.Contains(sb45, "vicinae") || !slices.Contains(sb45, "nodejs") {
		t.Fatalf("expected vicinae and nodejs in silverblue 45")
	}

	niri45 := selectPackages(packagesInstalled, Niri, ublueBase, strPtr(Main), "45")
	if !slices.Contains(niri45, "vicinae") || !slices.Contains(niri45, "nodejs") {
		t.Fatalf("expected vicinae and nodejs in niri 45")
	}
	if slices.Contains(niri45, "voxtype") {
		t.Fatalf("niri 45 must not include voxtype")
	}

	noctalia45 := selectPackages(packagesInstalled, Noctalia, noctaliaBase, strPtr(Main), "45")
	for _, expected := range []string{
		"monstar",
		"noctalia-desktop",
		"distrobox",
		"upower",
		"power-profiles-daemon",
		"ddcutil",
		"fprintd",
		"fprintd-pam",
		"gnome-keyring",
		"gnome-keyring-pam",
		"gvfs-fuse",
		"ghostty",
		"just",
	} {
		if !slices.Contains(noctalia45, expected) {
			t.Fatalf("expected %s in noctalia 45 packages", expected)
		}
	}
	for _, forbidden := range []string{
		"niri",
		"waybar",
		"rofi-wayland",
		"mako",
		"swaybg",
		"swayidle",
		"swaylock",
		"hypridle",
		"hyprlock",
		"hyprpaper",
		"hyprpicker",
		"xdg-desktop-portal-gnome",
		"mate-polkit",
		"mscore-fonts-all",
		"nodejs",
		"vicinae",
		"voxtype",
	} {
		if slices.Contains(noctalia45, forbidden) {
			t.Fatalf("noctalia 45 must not include %s", forbidden)
		}
	}

	noctalia44 := selectPackages(packagesInstalled, Noctalia, noctaliaBase, strPtr(Main), "44")
	for _, expected := range []string{"monstar", "mscore-fonts-all", "noctalia-desktop"} {
		if !slices.Contains(noctalia44, expected) {
			t.Fatalf("expected %s in noctalia 44 packages", expected)
		}
	}
}
