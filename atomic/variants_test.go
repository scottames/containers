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

	t.Run("upstream fedora silverblue keeps gdm and drops ublue", func(t *testing.T) {
		got := overlayDirectoriesFor(Silverblue, fedoraBase)
		want := []overlayDir{
			{Source: "atomic/files/common/etc", Destination: "/etc"},
			{Source: "atomic/files/gdm/etc", Destination: "/etc"},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})
}

func TestBuildReposFor(t *testing.T) {
	sbRepos := buildReposFor(Silverblue, "45")
	niriRepos := buildReposFor(Niri, "45")

	for _, r := range sbRepos {
		if strings.Contains(r, "FEDORA_MAJOR_VERSION") {
			t.Fatalf("unexpanded version placeholder in %s", r)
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
}

func TestSelectPackages(t *testing.T) {
	sb45 := selectPackages(packagesInstalled, Silverblue, strPtr(Main), "45")
	if slices.Contains(sb45, "niri") || slices.Contains(sb45, "mscore-fonts-all") {
		t.Fatalf("unexpected packages in silverblue 45")
	}
	if !slices.Contains(sb45, "ghostty") {
		t.Fatalf("expected shared package ghostty in silverblue 45")
	}

	sb44 := selectPackages(packagesInstalled, Silverblue, nil, "44")
	if !slices.Contains(sb44, "mscore-fonts-all") {
		t.Fatalf("expected mscore-fonts-all in fedora 44")
	}

	niri45 := selectPackages(packagesInstalled, Niri, strPtr(Main), "45")
	if !slices.Contains(niri45, "niri") || !slices.Contains(niri45, "hyprlock") {
		t.Fatalf("expected niri packages in niri 45")
	}
}
