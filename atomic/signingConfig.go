package main

import (
	"context"
	"dagger/atomic/internal/dagger"
	"fmt"
	"strings"
)

// ctrSigningConfig updates the container signature verification policy and
// registry attachment config.
func (a *Atomic) ctrSigningConfig(
	ctr *dagger.Container,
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
`, imageRegistry+"/"+imageName),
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

	policyUpdate := fmt.Sprintf(`.default = [{"type": "reject"}] |
.transports.docker = ((.transports.docker // {}) | with_entries(select(.key != ""))) |
.transports.docker."%s/%s" = [
		{
			"type": "sigstoreSigned",
			"keyPath": "%s",
			"signedIdentity": {
				"type": "matchRepository"
			}
		}
	]`, imageRegistry, imageName, cosignPubKeyPath)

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

// Verify the published image with its own policy in an isolated Fedora client.
func (a *Atomic) verifyPublished(ctx context.Context, image *dagger.Container, imageName string) error {
	if len(a.Digests) == 0 {
		return fmt.Errorf("no published image to verify")
	}
	name, digest, ok := strings.Cut(a.Digests[0], "@")
	if !ok {
		return fmt.Errorf("expected an immutable image reference: %s", name)
	}
	if i := strings.LastIndex(name, ":"); i > strings.LastIndex(name, "/") {
		name = name[:i]
	}
	for _, ref := range a.Digests[1:] {
		if !strings.HasSuffix(ref, "@"+digest) {
			return fmt.Errorf("published tags differ: %s and %s", a.Digests[0], ref)
		}
	}

	client := dag.Container().From("quay.io/fedora/fedora:"+latestFedoraVersion).
		WithExec([]string{"dnf", "install", "-y", "skopeo", "openssl", "jq", "diffutils"}).
		WithFile("/trusted.pub", a.Source.File("cosign.pub")).
		WithFile("/verify.sh", a.Source.File("atomic/scripts/verify-signature.sh"))
	for _, path := range []string{
		"/etc/containers/policy.json",
		"/etc/containers/registries.d/" + imageName + ".yaml",
		"/etc/pki/containers/" + imageName + ".pub",
	} {
		client = client.WithFile(path, image.File(path))
	}
	_, err := client.WithExec([]string{"bash", "/verify.sh", name, digest}).Sync(ctx)
	return err
}
