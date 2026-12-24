# Roadmap

Work not yet done. An entry is deleted once it is.

Each operation takes the filesystem first and paths after, and has its
counterpart in `osutil` where it makes sense on the real one.

## Copying between filesystems

- `CopyBetween(srcFS, dstFS afero.Fs, src, dst string) error` copies a file
  from one filesystem to another, of whatever kind each is. `copyFile` takes
  two already.
- `CopyToOs(srcFS afero.Fs, src, dst string) error` and
  `CopyFromOs(dstFS afero.Fs, src, dst string) error` are the same with the
  real filesystem at one end, here and in `osutil`.

## Copying a directory

`CopyDir(srcFS, dstFS afero.Fs, src, dst string) error` copies a directory with
everything in it, walking it with `afero.Walk` and giving each directory and
file the permissions of its source. `osutil.CopyDir(src, dst string) error`
does so on the real filesystem.

## Writing a file atomically

`WriteFileAtomic(fs afero.Fs, name string, data []byte, perm os.FileMode) error`
writes to a temporary file beside `name`, `.tmp-` and its name, and renames it,
so that a reader finds the old file or the new one and never half of it. The
temporary file is removed where anything fails.

## Comparing filesystems in tests

A package `fstest` with
`Equal(t *testing.T, fs1, fs2 afero.Fs, checkPermissions bool, msgAndArgs ...any)`,
which fails the test unless both hold the same directories and files, with the
same content and, if asked, the same permissions. It has to look for files only
the second one has, too.

## More in `osutil`

`MkdirAll`, `WriteFileAtomic` and others, as they are needed.
