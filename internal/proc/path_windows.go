//go:build windows

package proc

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// childPath returns the PATH a managed app should see. A GUI app launched
// from Explorer gets a stale PATH, so the machine and user values are read
// from the registry again, and the usual npm, pnpm and bun directories are
// added.
func childPath() string {
	machine := readRegistryPath(registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Control\Session Manager\Environment`)
	user := readRegistryPath(registry.CURRENT_USER, `Environment`)

	var extras []string
	if appData := os.Getenv("APPDATA"); appData != "" {
		extras = append(extras, filepath.Join(appData, "npm"))
	}
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		extras = append(extras, filepath.Join(localAppData, "pnpm"))
	}
	if profile := os.Getenv("USERPROFILE"); profile != "" {
		extras = append(extras, filepath.Join(profile, ".bun", "bin"))
	}
	extras = append(extras, machine, user, os.Getenv("PATH"))
	return dedupePath(extras)
}

func readRegistryPath(root registry.Key, key string) string {
	handle, err := registry.OpenKey(root, key, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer handle.Close()
	value, _, err := handle.GetStringValue("Path")
	if err != nil {
		return ""
	}
	return expandPercent(value)
}

func expandPercent(value string) string {
	for _, item := range os.Environ() {
		key, replacement, found := strings.Cut(item, "=")
		if !found || replacement == "" {
			continue
		}
		value = strings.ReplaceAll(value, "%"+key+"%", replacement)
	}
	return value
}

func dedupePath(values []string) string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.Split(value, ";") {
			part = strings.TrimSpace(strings.TrimRight(part, `\/`))
			if part == "" {
				continue
			}
			key := strings.ToLower(part)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, part)
		}
	}
	return strings.Join(out, ";")
}
