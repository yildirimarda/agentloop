// Package safefs writes the host's own files inside directories the agent container can also write
// (logs/): a symlink planted there must not redirect the write to another file of the user.
package safefs

import (
	"os"
	"syscall"
)

// WriteFile is os.WriteFile that first removes a symlink at path instead of following it.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, perm)
}

// OpenAppend opens path for appending (created when missing) and refuses to follow a symlink.
func OpenAppend(path string, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NOFOLLOW, perm)
}

// Create is os.Create that first removes a symlink at path instead of following it.
func Create(path string) (*os.File, error) {
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600) // transcripts can echo secrets
}
