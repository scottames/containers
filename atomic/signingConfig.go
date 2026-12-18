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

	policyUpdate := fmt.Sprintf(`.transports.docker =
{"%s/%s": [
		{
			"type": "sigstoreSigned",
			"keyPath": "%s",
			"signedIdentity": {
				"type": "matchRepository"
			}
		}
	]
} + (.transports.docker // {})`, imageRegistry, repo, cosignPubKeyPath) // TODO: git repo instead

	// Fedora 45 moved the vendor policy.json to /usr/share/containers/policy.json.
	// Copy it to /etc/containers/policy.json before applying the local override.
	return ctr.WithExec([]string{
		"sh", "-euc",
		`if [ ! -f /etc/containers/policy.json ]; then
  if [ ! -f /usr/share/containers/policy.json ]; then
    echo "Expected /etc/containers/policy.json or /usr/share/containers/policy.json to exist" >&2
    exit 1
  fi
  install -D -m 0644 /usr/share/containers/policy.json /etc/containers/policy.json
fi
exec yq -i -o=j "$1" /etc/containers/policy.json`,
		"--",
		policyUpdate,
	})
}
