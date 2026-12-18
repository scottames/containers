package main

import "fmt"

const (
	UblueOrg             = "ublue-os"
	FedoraAtomicRegistry = "quay.io"
	FedoraAtomicOrg      = "fedora-ostree-desktops"
	FedoraDesktop        = "fedora-desktop"
	BaseAtomic           = "base-atomic"
)

var scriptsPostPackageInstall = []string{
	"1Password.sh",
	"Zed.sh",
	"Obsidian.sh",
}

type baseImageSpec struct {
	Registry string
	Org      string
	Variant  string
	Suffix   string
}

func (b baseImageSpec) isUblue() bool {
	return b.Org == UblueOrg
}

type overlayDir struct {
	Source      string
	Destination string
}

func usesGDM(variant string) bool {
	return variant == Silverblue || variant == Niri
}

func resolveBaseImage(registry, org, variant string, suffix *string) baseImageSpec {
	// Noctalia builds from Fedora's desktop-ready base-atomic image (no DE).
	if variant == Noctalia {
		return baseImageSpec{
			Registry: FedoraAtomicRegistry,
			Org:      FedoraAtomicOrg,
			Variant:  BaseAtomic,
		}
	}

	spec := baseImageSpec{
		Registry: registry,
		Org:      org,
		Variant:  variant,
	}

	// Only ublue-os upstream tags carry a variant suffix (e.g. silverblue-main).
	if spec.isUblue() && suffix != nil {
		spec.Suffix = *suffix
	}

	// Niri builds on top of the Silverblue base image.
	if variant == Niri {
		spec.Variant = Silverblue
	}

	return spec
}

func overlayDirectoriesFor(variant string, base baseImageSpec) []overlayDir {
	dirs := []overlayDir{
		{
			Source:      "atomic/files/common/etc",
			Destination: "/etc",
		},
	}

	if usesGDM(variant) {
		dirs = append(dirs, overlayDir{
			Source:      "atomic/files/gdm/etc",
			Destination: "/etc",
		})
	}

	if base.isUblue() {
		dirs = append(dirs, overlayDir{
			Source:      "atomic/files/ublue/usr",
			Destination: "/usr",
		})
	} else {
		dirs = append(dirs, overlayDir{
			Source:      "atomic/files/fedora-desktop/etc",
			Destination: "/etc",
		})
	}

	if variant == Noctalia {
		dirs = append(dirs, overlayDir{
			Source:      "atomic/files/noctalia/etc",
			Destination: "/etc",
		})
	}

	return dirs
}

func prePackageScriptsFor(base baseImageSpec) []string {
	if base.isUblue() {
		return nil
	}

	return []string{"fedora-multimedia.sh"}
}

func postPackageScriptsFor(variant string, base baseImageSpec) []string {
	scripts := append([]string{}, scriptsPostPackageInstall...)
	if variant == Noctalia {
		scripts = append(scripts, "noctalia-setup.sh")
	}
	if !base.isUblue() {
		// Keep fedora-desktop-setup.sh last so dnf5 cache cleanup runs at the end.
		scripts = append(scripts, "fedora-desktop-setup.sh")
	}

	return scripts
}

func imageDescriptionFor(variant string, base baseImageSpec) string {
	if base.isUblue() {
		return "scottames' custom Fedora Silverblue native container image powered by Universal Blue."
	}

	return fmt.Sprintf("scottames' custom Fedora Atomic (%s) native container image.", variant)
}
