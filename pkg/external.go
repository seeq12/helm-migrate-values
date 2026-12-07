package pkg

import (
	"fmt"
	"helm.sh/helm/v3/pkg/chartutil"
	"os"
	"strings"
)

// External holds named data sources that migrations read with the external template function. Each source is
// a map loaded from a YAML or JSON file; the plugin doesn't interpret it beyond parsing.
type External map[string]map[string]interface{}

// LoadExternal parses --external flag values of the form NAME=FILE and loads each file.
func LoadExternal(specs []string) (External, error) {
	external := External{}

	for _, spec := range specs {
		name, file, ok := strings.Cut(spec, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" || file == "" {
			return nil, fmt.Errorf("invalid external data source %q: expected NAME=FILE", spec)
		}

		if _, exists := external[name]; exists {
			return nil, fmt.Errorf("external data source %q given more than once", name)
		}

		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("error reading external data source %q: %w", name, err)
		}

		values, err := chartutil.ReadValues(data)
		if err != nil {
			return nil, fmt.Errorf("error parsing external data source %q from %s: %w", name, file, err)
		}

		external[name] = values
	}

	return external, nil
}

// lookup backs the external template function. An unknown name is an error rather than an empty map: the
// caller forgot to provide the source, and continuing would silently drop the values the migration carries.
func (e External) lookup(name string) (map[string]interface{}, error) {
	values, ok := e[name]
	if !ok {
		return nil, fmt.Errorf("external data source %q was not provided; pass it with --external %s=<file>", name, name)
	}

	return values, nil
}
