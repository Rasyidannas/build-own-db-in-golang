# Chapter 1: Updating Files in Place

## `SaveData1`

Defined in `ch1/updating-files-in-place.go`:

```go
func SaveData1(path string, data []byte) error {
	fp, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0664)
	if err != nil {
		return err
	}

	defer fp.Close()

	_, err = fp.Write(data)
	if err != nil {
		return err
	}

	return fp.Sync()
}
```

### How it works

- **`os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0664)`** - opens `path` for writing. `O_CREATE` creates the file if missing, `O_TRUNC` clears existing contents, and `0664` sets permissions for newly created files.
- **`defer fp.Close()`** - ensures the file descriptor is closed when the function returns.
- **`fp.Write(data)`** - writes the byte slice to the file; any write error is returned.
- **`fp.Sync()`** - flushes file data to stable storage before returning, so a successful call means the data is persisted.

The function returns an `error` so callers can handle failures.

## `SaveData2`

Defined in `ch1/replacing-data-atomically-by-renaming-files.go`:

```go
func SaveData2(path string, data[]byte) error {
	tmp := fmt.Sprintf("%s.tmp.%d", path, randomInt())
	fp, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0664)
	if err != nil {
		return err
	}

	defer func() {
		fp.Close()
		if err != nil {
			os.Remove(tmp)
		}
	}()

	_, err = fp.Write(data)
	if err != nil {
		return err
	}

	err = fp.Sync()
	if err != nil {
		return err
	}

	return os.Rename(tmp, path)
}
```

### How it works

- **Creates a temp file** - writes to `<path>.tmp.<random>` instead of writing directly to `path`. `O_EXCL` avoids accidentally overwriting an existing temp file.
- **Writes and syncs temp file** - data is written and `fp.Sync()` persists it before replacing the target.
- **Renames atomically into place** - `os.Rename(tmp, path)` replaces the target path with the fully written temp file. On POSIX filesystems, rename over an existing path is atomic.
- **Cleans up on earlier errors** - the deferred function removes the temp file when `err` is set before rename.

### Why you don’t see multiple random files

On a successful run, the random `.tmp.*` file is renamed to the target `path`, so it no longer exists as a separate temp file. You would only expect leftover `.tmp.*` files if the process fails/crashes before cleanup or rename completes. Note: if `os.Rename` itself fails, the current code returns that error directly and the defer won’t remove `tmp` because it checks the local `err` variable, not rename’s returned error.

## How to run

`main.go` takes two CLI args: a file path and the content to write. It currently calls `SaveData2`.

```bash
go run ./ch1 ./output/hello.txt "Hello World"
```

Notes:
- Run the package (`./ch1`), not just `main.go`, because functions are defined across multiple files in the same package.
- Pass a **file path**, not a directory. Using `./output` fails with `open ./output: is a directory`.