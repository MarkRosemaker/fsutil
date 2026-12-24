// Package fsutil provides file operations on an afero.Fs, so that the code calling them can be tested without a disk.
// Its subpackage osutil has the same operations on the real filesystem.
package fsutil

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
)

// ErrSameFile is returned when the source and the destination of a copy are one file, which copying would empty.
var ErrSameFile = errors.New("source and destination are the same file")

// ErrIsDirectory is returned when the source of a copy is a directory, which is not a file to copy.
var ErrIsDirectory = errors.New("source is a directory")

// Copy copies a single file within the same filesystem, creating the directories dst is in. An existing dst is
// replaced, but left as it is where src cannot be copied.
func Copy(fs afero.Fs, src, dst string) error {
	if err := sameFile(fs, src, dst); err != nil {
		return err
	}

	return copyFile(fs, fs, src, dst)
}

// copyFile is the internal shared implementation.
func copyFile(srcFS, dstFS afero.Fs, src, dst string) (err error) {
	srcFile, err := srcFS.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	fi, err := srcFile.Stat()
	if err != nil {
		return err
	}

	if fi.IsDir() {
		return fmt.Errorf("copying %s to %s: %w", src, dst, ErrIsDirectory)
	}

	if err := MkdirAll(dstFS, filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	dstFile, err := dstFS.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		// a write can fail as late as Close
		if cerr := dstFile.Close(); err == nil {
			err = cerr
		}
	}()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	// Best-effort permission preservation
	_ = dstFS.Chmod(dst, fi.Mode().Perm())

	return dstFile.Sync()
}

// sameFile reports ErrSameFile where creating dst would truncate src before it is read.
func sameFile(fs afero.Fs, src, dst string) error {
	if filepath.Clean(src) == filepath.Clean(dst) {
		return fmt.Errorf("copying %s to %s: %w", src, dst, ErrSameFile)
	}

	// The same file under another name, such as a hard link, on a filesystem that can tell.
	srcInfo, err := fs.Stat(src)
	if err != nil {
		return nil //nolint:nilerr // opening src reports it
	}

	if dstInfo, err := fs.Stat(dst); err == nil && os.SameFile(srcInfo, dstInfo) {
		return fmt.Errorf("copying %s to %s: %w", src, dst, ErrSameFile)
	}

	return nil
}
