// Package safefs writes the host's own files inside directories the agent container can also write
// (logs/): a symlink planted there must not redirect the write to another file of the user, and a hard link
// must not turn the write into an edit of a tracked file.
package safefs

import (
	"fmt"
	"os"
	"syscall"
)

func removeSymlink(path string) error {
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return os.Remove(path)
	}
	return nil
}

// refuseHardLink closes f and returns an error when it has more than one name: a session can hard-link a
// tracked file to a name the host writes later.
func refuseHardLink(f *os.File, path string) error {
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok && sys.Nlink > 1 {
		f.Close()
		return fmt.Errorf("safefs: %s has %d hard links — refusing to write it", path, sys.Nlink)
	}
	return nil
}

// open opens without truncating, refuses a symlink and a hard-linked file, then truncates when asked.
func open(path string, flag int, perm os.FileMode, truncate bool) (*os.File, error) {
	f, err := os.OpenFile(path, flag|syscall.O_NOFOLLOW, perm)
	if err != nil {
		return nil, err
	}
	if err := refuseHardLink(f, path); err != nil {
		return nil, err
	}
	if truncate {
		if err := f.Truncate(0); err != nil {
			f.Close()
			return nil, err
		}
	}
	return f, nil
}

// WriteFile is os.WriteFile that first removes a symlink at path instead of following it, and refuses a
// file with more than one hard link.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	if err := removeSymlink(path); err != nil {
		return err
	}
	f, err := open(path, os.O_WRONLY|os.O_CREATE, perm, true)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// OpenAppend opens path for appending (created when missing) and refuses to follow a symlink or to open a
// file with more than one hard link.
func OpenAppend(path string, perm os.FileMode) (*os.File, error) {
	return open(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, perm, false)
}

// Create is os.Create that first removes a symlink at path instead of following it, and refuses a file with
// more than one hard link.
func Create(path string) (*os.File, error) {
	if err := removeSymlink(path); err != nil {
		return nil, err
	}
	return open(path, os.O_RDWR|os.O_CREATE, 0o600, true) // transcripts can echo secrets
}
