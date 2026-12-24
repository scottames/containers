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

	if !slices.ContainsFunc(niriRepos, func(r string) bool { return strings.Contains(r, "yalter/niri/repo/fedora-45/") }) {
		t.Fatalf("expected niri repo in niri build repos: %v", niriRepos)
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
	if slices.ContainsFunc(noctaliaRepos, func(r string) bool { return strings.Contains(r, "yalter/niri") }) {
		t.Fatal("slim desktop must not require the Niri repo")
	}
}

func TestDesktopProfiles(t *testing.T) {
	for _, version := range []string{"44", "45"} {
		for _, variant := range []string{Silverblue, Niri, Noctalia} {
			t.Run(variant+"/"+version, func(t *testing.T) {
				base := resolveBaseImage("ghcr.io", UblueOrg, variant, strPtr(Main))
				pkgs := selectPackages(packagesInstalled, variant, base, strPtr(Main), version)
				repos := strings.Join(append(buildReposFor(variant, base, version), imageReposFor(version)...), "\n")
				for _, retired := range []string{
					"awww", "fuzzel", "hokum", "hypridle", "hyprlock", "hyprpaper", "hyprpicker",
					"mako", "mate-polkit", "nodejs", "nwg-look", "rofi-wayland", "rofimoji",
					"swaybg", "swayidle", "swaylock", "vicinae", "voxtype", "waybar", "wlogout",
				} {
					if slices.Contains(pkgs, retired) {
						t.Errorf("unexpected package %s", retired)
					}
				}
				for _, retired := range []string{"scottames/hypr", "scottames/awww", "tofik/nwg-shell", "scottames/vicinae", "scottames/voxtype"} {
					if strings.Contains(repos, retired) {
						t.Errorf("unexpected repo %s", retired)
					}
				}
				if slices.Contains(pkgs, "niri") != (variant == Niri) {
					t.Error("unexpected Niri selection")
				}
				wantShell := variant != Silverblue
				if slices.Contains(pkgs, "noctalia-desktop") != wantShell ||
					strings.Contains(repos, "scottames/noctalia/repo/fedora-"+version+"/") != wantShell {
					t.Error("unexpected Noctalia suite or repo selection")
				}
				if slices.Contains(postPackageScriptsFor(variant, base), "noctalia-setup.sh") != (variant == Noctalia) {
					t.Error("only the slim desktop should enable greetd")
				}
			})
		}
	}
}

func TestSelectPackages(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	noctaliaBase := resolveBaseImage("ghcr.io", "ublue-os", Noctalia, strPtr(Main))

	sb45 := selectPackages(packagesInstalled, Silverblue, ublueBase, strPtr(Main), "45")
	if slices.Contains(sb45, "distrobox") {
		t.Fatalf("unexpected packages in ublue silverblue 45")
	}

	niri45 := selectPackages(packagesInstalled, Niri, ublueBase, strPtr(Main), "45")
	for _, expected := range []string{"monstar", "gnome-keyring", "grim", "xdg-desktop-portal-gnome", "wl-clipboard"} {
		if !slices.Contains(niri45, expected) {
			t.Errorf("expected %s in niri 45 packages", expected)
		}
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
		"xdg-desktop-portal-gnome",
		"mscore-fonts-all",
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
