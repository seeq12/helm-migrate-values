package pkg

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestLoadExternal(t *testing.T) {
	req := require.New(t)

	external, err := LoadExternal([]string{"settings=test-external/settings.json"})
	req.NoError(err)
	req.Equal(External{"settings": {
		"database/max-connections": float64(300),
		"login/banner":             "Scheduled maintenance tonight",
	}}, external)
}

func TestLoadExternal_None(t *testing.T) {
	external, err := LoadExternal(nil)
	require.NoError(t, err)
	assert.Empty(t, external)
}

func TestLoadExternal_Errors(t *testing.T) {
	testCases := []struct {
		name     string
		specs    []string
		contains string
	}{
		{"missing separator", []string{"settings"}, "expected NAME=FILE"},
		{"empty name", []string{"=test-external/settings.json"}, "expected NAME=FILE"},
		{"empty file", []string{"settings="}, "expected NAME=FILE"},
		{"duplicate name", []string{"settings=test-external/settings.json", "settings=test-external/settings.json"}, "more than once"},
		{"missing file", []string{"settings=test-external/missing.json"}, "error reading"},
		{"not a map", []string{"settings=test-external/list.yaml"}, "error parsing"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadExternal(tc.specs)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.contains)
		})
	}
}

func TestMigrate_External(t *testing.T) {
	req := require.New(t)

	external, err := LoadExternal([]string{"settings=test-external/settings.json"})
	req.NoError(err)

	migrated, err := MigrateFromPath(helmStoredValues(t, `{"size": "large"}`), 1, nil, "test-migrations/external", external, *NewLogger(false))
	req.NoError(err)

	// features/foo/enabled is absent from the source, so the migration leaves foo unset.
	req.Equal(map[string]interface{}{
		"size": "large",
		"database": map[string]interface{}{
			"maxConnections": float64(300),
		},
		"login": map[string]interface{}{
			"banner": "Scheduled maintenance tonight",
		},
	}, migrated)

	out, err := MarshalValues(migrated)
	req.NoError(err)
	req.Contains(string(out), "maxConnections: 300\n")
}

func TestMigrate_ExternalEmptySource(t *testing.T) {
	migrated, err := MigrateFromPath(helmStoredValues(t, `{"size": "large"}`), 1, nil, "test-migrations/external", External{"settings": {}}, *NewLogger(false))
	require.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"size": "large"}, migrated)
}

func TestMigrate_ExternalNotProvided(t *testing.T) {
	for name, external := range map[string]External{"nil": nil, "other source": {"other": {}}} {
		t.Run(name, func(t *testing.T) {
			_, err := MigrateFromPath(helmStoredValues(t, `{"size": "large"}`), 1, nil, "test-migrations/external", external, *NewLogger(false))
			require.Error(t, err)
			assert.Contains(t, err.Error(), `external data source "settings" was not provided`)
		})
	}
}

func TestMigrate_ExternalWithEmptyValues(t *testing.T) {
	req := require.New(t)

	external, err := LoadExternal([]string{"settings=test-external/settings.json"})
	req.NoError(err)

	migrated, err := MigrateFromPath(map[string]interface{}{}, 1, nil, "test-migrations/external", external, *NewLogger(false))
	req.NoError(err)
	req.Equal(map[string]interface{}{
		"database": map[string]interface{}{
			"maxConnections": float64(300),
		},
		"login": map[string]interface{}{
			"banner": "Scheduled maintenance tonight",
		},
	}, migrated)
}

func TestMigrate_EmptyValuesWithoutExternal(t *testing.T) {
	migrated, err := MigrateFromPath(map[string]interface{}{}, 1, nil, "test-migrations/external", nil, *NewLogger(false))
	require.NoError(t, err)
	assert.Nil(t, migrated)
}
