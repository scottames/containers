package main

import (
	"context"
	"dagger/atomic/internal/dagger"
	"fmt"
)

const (
	// renovate: datasource=docker depName=quay.io/fedora-ostree-desktops/silverblue
	latestFedoraVersion = "45"
)

var (
	labels = map[string]string{
		"io.artifacthub.package.readme-url": "https://raw.githubusercontent.com/scottames/containers/main/atomic/README.md",
		"org.opencontainers.image.url":      "https://github.com/scottames/containers/tree/main/atomic",
	}
)

func (a *Atomic) resolvedBase() baseImageSpec {
	return resolveBaseImage(a.Registry, a.Org, a.Variant, a.Suffix)
}

func (a *Atomic) getPackageListFrom(packageMap map[string]map[string][]string) []string {
	return selectPackages(packageMap, a.Variant, a.resolvedBase(), a.Suffix, a.ReleaseVersion)
}

func (a *Atomic) scriptFiles(names []string) []*dagger.File {
	files := make([]*dagger.File, 0, len(names))
	for _, script := range names {
		files = append(files, a.Source.File(
			fmt.Sprintf("atomic/scripts/%s", script),
		))
	}

	return files
}

// fedoraAtomic defines the custom Fedora Atomic container image
//
// the container and publish functions both refer to this as their source
func (a *Atomic) fedoraAtomic(ctx context.Context) (*dagger.Fedora, error) {
	base := a.resolvedBase()
	opts := dagger.FedoraOpts{
		Registry: base.Registry,
		Org:      base.Org,
		Tag:      a.Tag,
		Variant:  base.Variant,
		Suffix:   base.Suffix,
	}

	fedora := dag.Fedora(opts)

	version, err := fedora.ReleaseVersion(ctx)
	if err != nil {
		version, err = fedora.Date(ctx)
		if err != nil {
			return nil, err
		}
	}

	a.ReleaseVersion = version

	a.Tags, err = fedora.DefaultTags(ctx,
		dagger.FedoraDefaultTagsOpts{Latest: latestFedoraVersion == version},
	)
	if err != nil {
		return nil, err
	}

	fedora, err = a.fedoraWithLabelsFromCLI(fedora)
	if err != nil {
		return nil, err
	}

	imageDescription := imageDescriptionFor(a.Variant, base)

	if !a.SkipDefaultLabels {
		fedora, err = a.fedoraWithDefaultLabels(ctx, fedora)
		if err != nil {
			return nil, err
		}
	}

	fedora = fedora.WithDescription(imageDescription)

	for _, dir := range overlayDirectoriesFor(a.Variant, base) {
		fedora = fedora.WithDirectory(
			dir.Destination,
			a.Source.Directory(dir.Source),
		)
	}

	if preScripts := a.scriptFiles(prePackageScriptsFor(base)); len(preScripts) > 0 {
		fedora = fedora.WithExecScripts(
			preScripts,
			true, // true => pre package install
		)
	}

	if a.Variant == Noctalia || a.Variant == Niri {
		// Select the COPR shell with the lock screen PAM service before installing the suite.
		fedora = fedora.WithExec([]string{
			"dnf5", "-y", "install",
			"--from-repo=copr:copr.fedorainfracloud.org:scottames:noctalia",
			"noctalia",
		}, true)
		fedora = fedora.WithExec([]string{
			"sh", "-ec", "rpm -ql noctalia | grep -Fx /usr/lib/pam.d/noctalia",
		}, false)
	}

	finalReposForBuild := buildReposFor(a.Variant, base, version)
	finalReposForImage := imageReposFor(version)

	// Fedora is derived from the installed dagger module dependency
	return fedora.
			// true => keep repo in final image
			WithReposFromUrls(finalReposForImage, true).
			// false => delete repo file in final image
			WithReposFromUrls(finalReposForBuild, false).
			WithPackagesInstalled(
				a.getPackageListFrom(packagesInstalled),
			).
			WithPackagesRemoved(
				a.getPackageListFrom(packagesRemoved),
			).
			WithExecScripts(
				a.scriptFiles(postPackageScriptsFor(a.Variant, base)),
				false, // false => post package install
			).
			WithExec(
				[]string{"update-ca-trust"},
				false, // false => post package install
			),
		nil
}
