package main

func selectPackages(
	packageMap map[string]map[string][]string,
	variant string,
	base baseImageSpec,
	suffix *string,
	releaseVersion string,
) []string {
	packages := []string{}
	resolvedSuffix := Main
	if suffix != nil && *suffix != "" {
		resolvedSuffix = *suffix
	}

	keys := []string{All, variant, resolvedSuffix, releaseVersion}
	if !base.isUblue() {
		keys = append(keys, FedoraDesktop)
	}

	for _, opts := range sliceStringProduct(keys) {
		p, ok := packageMap[opts[0]][opts[1]]
		if ok {
			packages = append(packages, p...)
		}
	}

	return packages
}

func buildReposFor(variant string, base baseImageSpec, releaseVersion string) []string {
	repos := append([]string{}, reposForBuild[All]...)
	if !base.isUblue() {
		repos = append(repos, fedoraMultimediaRepo)
	}
	if variantRepos, ok := reposForBuild[variant]; ok {
		repos = append(repos, variantRepos...)
	}

	return replaceStringInSlice(repos, "FEDORA_MAJOR_VERSION", releaseVersion)
}

func imageReposFor(releaseVersion string) []string {
	return replaceStringInSlice(reposForImage, "FEDORA_MAJOR_VERSION", releaseVersion)
}

func sliceStringProduct(ss []string) [][]string {
	r := [][]string{}
	for _, one := range ss {
		for _, two := range ss {
			r = append(r, []string{one, two})
		}
	}

	return r
}

const (
	All        = "all"
	Main       = "main"
	Niri       = "niri"
	Noctalia   = "noctalia"
	Nvidia     = "nvidia"
	Silverblue = "silverblue"

	fedoraMultimediaRepo = "https://negativo17.org/repos/fedora-multimedia.repo"
)

var (
	// Build-only repositories; removed from the final image.
	reposForBuild = map[string][]string{
		All: {
			"https://pkgs.tailscale.com/stable/fedora/tailscale.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/anomalyco/repo/fedora-FEDORA_MAJOR_VERSION/scottames-anomalyco-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/ghostty/repo/fedora-FEDORA_MAJOR_VERSION/scottames-ghostty-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/herdrdev/repo/fedora-FEDORA_MAJOR_VERSION/scottames-herdrdev-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/mise/repo/fedora-FEDORA_MAJOR_VERSION/scottames-mise-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/xremap/repo/fedora-FEDORA_MAJOR_VERSION/scottames-xremap-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/zennotes/repo/fedora-FEDORA_MAJOR_VERSION/scottames-zennotes-fedora-FEDORA_MAJOR_VERSION.repo",
		},
		Silverblue: {
			"https://copr.fedorainfracloud.org/coprs/scottames/vicinae/repo/fedora-FEDORA_MAJOR_VERSION/scottames-vicinae-fedora-FEDORA_MAJOR_VERSION.repo",
		},
		Niri: {
			"https://copr.fedorainfracloud.org/coprs/scottames/vicinae/repo/fedora-FEDORA_MAJOR_VERSION/scottames-vicinae-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/yalter/niri/repo/fedora-FEDORA_MAJOR_VERSION/yalter-niri-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/awww/repo/fedora-FEDORA_MAJOR_VERSION/scottames-awww-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/monstar/repo/fedora-FEDORA_MAJOR_VERSION/scottames-monstar-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/hypr/repo/fedora-FEDORA_MAJOR_VERSION/scottames-hypr-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/tofik/nwg-shell/repo/fedora-FEDORA_MAJOR_VERSION/tofik-nwg-shell-fedora-FEDORA_MAJOR_VERSION.repo",
		},
		Noctalia: {
			"https://copr.fedorainfracloud.org/coprs/scottames/monstar/repo/fedora-FEDORA_MAJOR_VERSION/scottames-monstar-fedora-FEDORA_MAJOR_VERSION.repo",
			"https://copr.fedorainfracloud.org/coprs/scottames/noctalia/repo/fedora-FEDORA_MAJOR_VERSION/scottames-noctalia-fedora-FEDORA_MAJOR_VERSION.repo",
		},
	}
	// for layering, primarily because these packages do not play well with opt
	reposForImage = []string{
		"https://repo.vivaldi.com/stable/vivaldi-fedora.repo",
		"https://copr.fedorainfracloud.org/coprs/imput/helium/repo/fedora-FEDORA_MAJOR_VERSION/imput-helium-fedora-FEDORA_MAJOR_VERSION.repo",
		"https://copr.fedorainfracloud.org/coprs/scottames/zen-browser/repo/fedora-FEDORA_MAJOR_VERSION/scottames-zen-browser-fedora-FEDORA_MAJOR_VERSION.repo",
	}
	packagesRemoved = map[string]map[string][]string{
		Silverblue: {
			Nvidia: {
				// https://github.com/ublue-os/hwe/blob/main/nvidia-install.sh#L29C19-L29C56
				//  not using any applicable hardware. Extension has root-only
				//  permission on metadata, causing errors with gext interaction
				"gnome-shell-extension-supergfxctl-gex",
				"supergfxctl",
			},
		},
		All: {
			All: {
				"opensc", // breaks Yubikey
			},
		},
	}
	packagesInstalled = map[string]map[string][]string{
		FedoraDesktop: {
			All: {
				"distrobox",
			},
		},
		Noctalia: {
			All: {
				"ddcutil",
				"fprintd",
				"fprintd-pam",
				"gnome-keyring",
				"gnome-keyring-pam",
				"gvfs-fuse",
				"gvfs-mtp",
				"gvfs-nfs",
				"gvfs-smb",
				"just",
				"monstar", // from copr:scottames/monstar
				"noctalia-desktop",
				"power-profiles-daemon",
				"upower",
			},
		},
		Silverblue: {
			All: {
				"nodejs",  // required for vicinae extensions
				"vicinae", // from copr:scottames/vicinae
			},
		},
		Niri: {
			All: {
				"gnome-keyring",
				"nodejs",  // required for vicinae extensions
				"vicinae", // from copr:scottames/vicinae
				"grim",
				"mako",
				"monstar",  // from copr:scottames/monstar
				"niri",     // from copr:yalter/niri
				"nwg-look", // from copr:tofik/nwg-shell
				"pavucontrol",
				"mate-polkit",
				"rofi-wayland",
				"rofimoji",
				"slurp",
				"swaybg",
				"swayidle",
				"swaylock",
				"awww", // from copr:scottames/awww
				"waybar",
				"wlogout",
				"wtype",
				"xdg-desktop-portal-gnome",
				"xdg-desktop-portal-gtk",

				// from copr:scottames/hypr
				"hypridle",
				"hyprlock",
				"hyprpaper",
				"hyprpicker",
			},
		},
		All: {
			// mscore-fonts-all is unavailable in the Fedora 45 repositories.
			"44": {
				"mscore-fonts-all",
			},
			All: {
				// Installed via script
				// "1password",
				// "1password-cli",

				"adobe-source-code-pro-fonts",
				"arm-image-installer",
				"cascadia-code-fonts",
				"dbus-x11",
				"firewall-config",
				"fish",
				"ghostty", // from copr:scottames/ghostty
				// https://fedoraproject.org/wiki/Changes/Modular_GnuPG_Packaging
				"gnupg2",           // gpg executable
				"gnupg2-dirmngr",   // certificate management service
				"gnupg2-gpg-agent", // cryptographic agent
				"gnupg2-gpgconf",   // core configuration utilities
				"gnupg2-scdaemon",  // SmartCard daemon
				"gnupg2-utils",     // non-essential utilities
				"google-droid-sans-fonts",
				"google-droid-sans-mono-fonts",
				"google-go-mono-fonts",
				"google-noto-color-emoji-fonts",
				"google-noto-emoji-fonts",
				"google-noto-fonts-common",
				"google-roboto-fonts",
				"fira-code-fonts",
				"fuse",       // AppImage
				"fuse-libs",  //  .. required
				"herdr-app",  // from copr:scottames/herdrdev
				"herdr-core", // from copr:scottames/herdrdev
				"hex",        // from copr:scottames/anomalyco
				"hokum",      // from copr:scottames/anomalyco
				"ibm-plex-mono-fonts",
				"iotop",
				"jetbrains-mono-fonts-all",
				"langpacks-en",
				"libadwaita",
				"light",
				"lm_sensors", // required by freon gnome-ext
				"mise",       // from copr:scottames/mise
				"mosh",
				"netcat",
				"NetworkManager-tui",
				"open-sans-fonts",
				"pam-u2f",
				"pamu2fcfg",
				"pipx",
				"podman-compose",
				"podman-tui",
				"powerline-fonts",
				"powertop",
				"pulseaudio-utils",
				"skopeo",
				"tailscale",
				"udica",
				"wl-clipboard",
				"xclip",
				"yubico-piv-tool-devel",
				"yubikey-manager",
				"yubikey-manager-qt",
				"ydotool",
				"xremap",
				"zennotes",

				// Qemu / Virt-manager
				"edk2-ovmf",
				"genisoimage",
				"libvirt",
				"qemu",
				"qemu-char-spice",
				"qemu-device-display-virtio-gpu",
				"qemu-device-display-virtio-vga",
				"qemu-device-usb-redirect",
				"qemu-img",
				"qemu-system-x86-core",
				"qemu-user-binfmt",
				"qemu-user-static",
				"virt-manager",
				"virt-viewer",
				// Required for ZSA voyager
				"gtk3",
				"libusb",
				"webkit2gtk4.1",
			},
		},
	}
)
