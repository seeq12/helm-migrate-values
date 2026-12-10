package internal

import (
	"fmt"

	"github.com/pkg/errors"
	"helm.sh/helm/v4/pkg/action"
	ri "helm.sh/helm/v4/pkg/release"
	release "helm.sh/helm/v4/pkg/release/v1"
)

func GetRelease(name string, listAction *action.List) (*release.Release, error) {
	listAction.Deployed = true
	listAction.SetStateMask()

	releases, err := listAction.Run()
	if err != nil {
		return nil, err
	}

	for _, r := range releases {
		rel, err := toV1Release(r)
		if err != nil {
			return nil, err
		}
		if rel != nil && rel.Name == name {
			return rel, nil
		}
	}

	return nil, errors.New("Could not find a Helm release matching the given release name.")
}

// toV1Release converts the Releaser interface helm v4's actions return into a chart v2 release, the only kind
// of release helm v4 currently stores. This mirrors the unexported releaserToV1Release in helm's pkg/action.
func toV1Release(r ri.Releaser) (*release.Release, error) {
	switch rel := r.(type) {
	case *release.Release:
		return rel, nil
	case release.Release:
		return &rel, nil
	case nil:
		return nil, nil
	default:
		return nil, fmt.Errorf("unsupported release type: %T", r)
	}
}
