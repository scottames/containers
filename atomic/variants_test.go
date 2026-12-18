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

	t.Run("silverblue switched to upstream fedora", func(t *testing.T) {
		got := resolveBaseImage(FedoraAtomicRegistry, FedoraAtomicOrg, Silverblue, nil)
		if got.isUblue() {
			t.Fatalf("expected non-ublue base")
		}
		if got.Registry != FedoraAtomicRegistry || got.Org != FedoraAtomicOrg || got.Variant != Silverblue || got.Suffix != "" {
			t.Fatalf("unexpected base spec: %+v", got)
		}
	})
}

func TestOverlayDirectoriesFor(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	fedoraBase := baseImageSpec{Registry: FedoraAtomicRegistry, Org: FedoraAtomicOrg, Variant: Silverblue}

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
		got := overlayDirectoriesFor(Silverblue, fedoraBase)
		want := []overlayDir{
			{Source: "atomic/files/common/etc", Destination: "/etc"},
			{Source: "atomic/files/gdm/etc", Destination: "/etc"},
			{Source: "atomic/files/fedora-desktop/etc", Destination: "/etc"},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})
}

func TestScriptsForBase(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	fedoraBase := baseImageSpec{Registry: FedoraAtomicRegistry, Org: FedoraAtomicOrg, Variant: Silverblue}

	if pre := prePackageScriptsFor(ublueBase); len(pre) != 0 {
		t.Fatalf("expected no pre scripts for ublue, got %v", pre)
	}
	if pre := prePackageScriptsFor(fedoraBase); !slices.Equal(pre, []string{"fedora-multimedia.sh"}) {
		t.Fatalf("unexpected pre scripts for fedora base: %v", pre)
	}

	if post := postPackageScriptsFor(ublueBase); slices.Contains(post, "fedora-desktop-setup.sh") {
		t.Fatalf("ublue should not run fedora-desktop-setup.sh: %v", post)
	}
	if post := postPackageScriptsFor(fedoraBase); !slices.Contains(post, "fedora-desktop-setup.sh") {
		t.Fatalf("fedora base should run fedora-desktop-setup.sh: %v", post)
	}
}

func TestBuildReposFor(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	fedoraBase := baseImageSpec{Registry: FedoraAtomicRegistry, Org: FedoraAtomicOrg, Variant: Silverblue}

	sbRepos := buildReposFor(Silverblue, ublueBase, "45")
	niriRepos := buildReposFor(Niri, ublueBase, "45")
	fedoraSbRepos := buildReposFor(Silverblue, fedoraBase, "45")

	for _, r := range sbRepos {
		if strings.Contains(r, "FEDORA_MAJOR_VERSION") {
			t.Fatalf("unexpanded version placeholder in %s", r)
		}
		if strings.Contains(r, "negativo17.org") {
			t.Fatalf("ublue silverblue should not add negativo17 repo: %s", r)
		}
		for _, niriOnly := range []string{"yalter/niri", "scottames/hypr", "scottames/awww", "scottames/monstar", "tofik/nwg-shell"} {
			if strings.Contains(r, niriOnly) {
				t.Fatalf("silverblue should not include niri-only repo %s", r)
			}
		}
	}

	if !slices.ContainsFunc(niriRepos, func(r string) bool { return strings.Contains(r, "yalter/niri/repo/fedora-45/") }) {
		t.Fatalf("expected niri repo in niri build repos: %v", niriRepos)
	}

	if !slices.Contains(fedoraSbRepos, fedoraMultimediaRepo) {
		t.Fatalf("expected negativo17 multimedia repo for upstream fedora base: %v", fedoraSbRepos)
	}
}

func TestSelectPackages(t *testing.T) {
	ublueBase := baseImageSpec{Registry: "ghcr.io", Org: UblueOrg, Variant: Silverblue, Suffix: Main}
	fedoraBase := baseImageSpec{Registry: FedoraAtomicRegistry, Org: FedoraAtomicOrg, Variant: Silverblue}

	sb45 := selectPackages(packagesInstalled, Silverblue, ublueBase, strPtr(Main), "45")
	if slices.Contains(sb45, "niri") || slices.Contains(sb45, "mscore-fonts-all") || slices.Contains(sb45, "distrobox") {
		t.Fatalf("unexpected packages in ublue silverblue 45")
	}
	if !slices.Contains(sb45, "ghostty") {
		t.Fatalf("expected shared package ghostty in silverblue 45")
	}

	fedoraSb45 := selectPackages(packagesInstalled, Silverblue, fedoraBase, nil, "45")
	if !slices.Contains(fedoraSb45, "distrobox") {
		t.Fatalf("expected distrobox for upstream fedora base")
	}

	sb44 := selectPackages(packagesInstalled, Silverblue, ublueBase, nil, "44")
	if !slices.Contains(sb44, "mscore-fonts-all") {
		t.Fatalf("expected mscore-fonts-all in fedora 44")
	}

	niri45 := selectPackages(packagesInstalled, Niri, ublueBase, strPtr(Main), "45")
	if !slices.Contains(niri45, "niri") || !slices.Contains(niri45, "hyprlock") {
		t.Fatalf("expected niri packages in niri 45")
	}
}
