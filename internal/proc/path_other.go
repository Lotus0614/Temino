//go:build !windows

package proc

import "os"

// childPath returns the PATH a managed app should see. On macOS and Linux a
// GUI app inherits the login environment, which is what the app needs.
func childPath() string {
	return os.Getenv("PATH")
}
