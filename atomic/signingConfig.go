package main

import (
	"dagger/atomic/internal/dagger"
	"fmt"
)

// ctrSigningConfig updates the container signature verification policy and
// registry attachment config.
func (a *Atomic) ctrSigningConfig(
	ctr *dagger.Container,
	repo string,
	imageRegistry string,
	imageName string,
	imageVersion string,
) *dagger.Container {
	registriesD := fmt.Sprintf("/etc/containers/registries.d/%s.yaml", imageName)

	yq := dag.Container().From("docker.io/mikefarah/yq")
	cosignPubKeyPath := fmt.Sprintf("/etc/pki/containers/%s.pub", imageName)

	ctr = ctr.
		WithFile("/usr/bin/yq", yq.File("/usr/bin/yq")).
		WithFile(cosignPubKeyPath, a.Source.File("cosign.pub")).
		WithNewFile(
			registriesD,
			fmt.Sprintf(`docker:
  %s:
      use-sigstore-attachments: true
`, imageRegistry),
			dagger.ContainerWithNewFileOpts{
				Permissions: 0644,
				Owner:       "root",
			})

	if a.resolvedBase().isUblue() {
		imageInfo := fmt.Sprintf(`{
  "image-ref": "ostree-image-signed:docker://%s/%s",
  "image-tag": "%s"
}`, imageRegistry, imageName, imageVersion)
		ctr = ctr.WithNewFile(
			"/usr/share/ublue-os/image-info.json",
			imageInfo,
			dagger.ContainerWithNewFileOpts{
				Permissions: 0644,
				Owner:       "root",
			},
		)
	}

	return ctr.WithExec([]string{
		"yq", "-i", "-o=j",
		fmt.Sprintf(`.transports.docker =
{"%s/%s": [
		{
			"type": "sigstoreSigned",
			"keyPath": "%s",
			"signedIdentity": {
				"type": "matchRepository"
			}
		}
	]
} + (.transports.docker // {})`, imageRegistry, repo, cosignPubKeyPath), // TODO: git repo instead
		"/etc/containers/policy.json",
	})
}
