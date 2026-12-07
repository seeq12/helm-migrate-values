package pkg

import (
	"bytes"
	"fmt"
	"github.com/Masterminds/sprig/v3"
	"helm.sh/helm/v3/pkg/chartutil"
	"os"
	"sigs.k8s.io/yaml"
	"slices"
	"strings"
	"text/template"
)

func MigrateFromPath(currentConfig map[string]interface{}, vFrom int, vTo *int, migrationsDir string, external External, log Logger) (map[string]interface{}, error) {

	// With external data, a migration can build values even from empty user-supplied values, so only skip
	// when there is neither.
	if len(currentConfig) == 0 && len(external) == 0 {
		log.Warning("No existing user-supplied values to migrate")
		return nil, nil
	}

	info, err := os.Stat(migrationsDir)

	if err != nil {
		if os.IsNotExist(err) {
			log.Warning("No migrations found.")
			return nil, nil
		}

		if os.IsPermission(err) {
			return nil, fmt.Errorf("permission denied while checking for migrations directory: %w", err)
		}

		return nil, fmt.Errorf("error checking for migrations directory: %w", err)
	}
	if info != nil && !info.IsDir() {
		log.Warning("No migrations found.")
		return nil, nil
	}

	log.Debug("migrating user-supplied values from migrations in path: %s", migrationsDir)

	mp, err := NewFileSystemMigrationProvider(migrationsDir)
	if err != nil {
		return nil, fmt.Errorf("error creating migration provider: %w", err)
	}

	return Migrate(currentConfig, vFrom, vTo, mp, external, log)
}

// Migrate applies each migration past vFrom, up to and including vTo when it is set. external supplies the
// named data sources migrations can read with the external template function; it may be nil.
func Migrate(currentConfig map[string]interface{}, vFrom int, vTo *int, mp MigrationProvider, external External, log Logger) (map[string]interface{}, error) {

	log.Debug("migrating user-supplied values")
	versions := slices.Sorted(mp.GetVersions())

	if len(versions) == 0 {
		log.Warning("No migrations found")
		return nil, nil
	}

	migratedConfig, err := toValues(currentConfig)
	if err != nil {
		return nil, fmt.Errorf("error copying user-supplied values: %w", err)
	}

	for _, version := range versions {
		if version > vFrom {
			if vTo != nil && version > *vTo {
				break
			}

			log.Debug("loading migration template for version: %d", version)
			mTemplate, err := mp.GetTemplateFor(version)
			if err != nil {
				return nil, fmt.Errorf("error retrieving migration template: %w", err)
			}

			log.Debug("applying migration template for version: %d", version)
			migratedConfig, err = apply(migratedConfig, mTemplate, external)
			if err != nil {
				return nil, fmt.Errorf("error applying migration: %w", err)
			}
		}
	}

	return migratedConfig, nil
}

func apply(valuesData map[string]interface{}, mTemplate string, external External) (map[string]interface{}, error) {
	parsedTemplate, err := template.New("migration").Funcs(extraFuncs(external)).Parse(mTemplate)
	if err != nil {
		return nil, fmt.Errorf("error parsing migration template: %w", err)
	}

	var renderedMigrationBuf bytes.Buffer
	err = parsedTemplate.Execute(&renderedMigrationBuf, valuesData)
	if err != nil {
		return nil, fmt.Errorf("error executing migration template: %w", err)
	}

	migratedConfig, err := chartutil.ReadValues(renderedMigrationBuf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("error parsing migrated yaml values %w", err)
	}

	return migratedConfig, nil
}

// toValues deep-copies values through the same decoder apply uses, so the first migration sees the same types
// as every later one, and a migration can't modify the caller's values.
func toValues(values map[string]interface{}) (map[string]interface{}, error) {
	data, err := MarshalValues(values)
	if err != nil {
		return nil, err
	}

	return chartutil.ReadValues(data)
}

// MarshalValues writes values as YAML the way Helm does, so numbers decoded as float64 are written as
// integers where they are whole (1000000, not 1e+06).
func MarshalValues(values map[string]interface{}) ([]byte, error) {
	return yaml.Marshal(values)
}

// Modified from https://github.com/helm/helm/blob/2feac15cc3252c97c997be2ced1ab8afe314b429/pkg/engine/funcs.go#L43
func extraFuncs(external External) template.FuncMap {
	f := sprig.TxtFuncMap()
	delete(f, "env")
	delete(f, "expandenv")

	f["quoteEach"] = quoteEach
	f["toYaml"] = toYaml
	f["external"] = external.lookup

	return f
}

func quoteEach(s []interface{}) (string, error) {
	var quoted []string
	for _, v := range s {
		str, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("quoteEach: expected all elements to be strings, got %T", v)
		}
		quoted = append(quoted, fmt.Sprintf("%q", str))
	}
	return strings.Join(quoted, ", "), nil
}

func toYaml(t any) string {
	result, _ := yaml.Marshal(t)
	return string(result)
}
