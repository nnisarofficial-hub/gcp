# Week 2 Project — `gcp`
### A reimplementation of the `cp` command in Go

---

## What You're Building

`cp` copies files and directories. You've used it countless times. This week you'll build your own version called `gcp`.

The naive version takes 10 lines. That's not what you're building. The interesting part is:

- **Single file copy:** a goroutine copies the file in 32KB chunks while the main goroutine reads progress updates from a channel and renders a live progress bar
- **Directory copy:** files are dispatched into a jobs channel and a fixed pool of worker goroutines processes them concurrently — the same pattern used in real tools like `rsync` and `kubectl`

This is Week 2's project because everything in it requires goroutines and channels. If you find yourself solving it without touching those, you're doing it wrong.

---

## What You'll Learn

- Goroutines — launching them and what happens if you forget to wait for them
- Channels — sending and receiving data between goroutines, closing channels
- `sync.WaitGroup` — waiting for multiple goroutines to finish
- Worker pool pattern — bounded concurrency with a jobs channel
- Chunked file I/O — reading and writing in fixed-size pieces
- `filepath.WalkDir` — recursively walking a directory tree

---

## Prerequisites

- Week 1 (`gls`) is complete and pushed to GitHub
- You understand how `flag.Parse()` works
- You understand how `os.ReadDir` and `os.DirEntry` work

---

## Final Output

```bash
# Copy a single file — shows a live progress bar
$ gcp photo.jpg /tmp/photo.jpg
[==========>         ] 54%  (2.1 MB / 3.9 MB)

# When done
[====================] 100%  (3.9 MB / 3.9 MB)
✓ copied photo.jpg → /tmp/photo.jpg

# Copy a directory
$ gcp -r ./src ./src-backup
Copying 1/24: main.go
Copying 2/24: handler.go
...
✓ copied 24 files

# Error: directory without -r
$ gcp ./src /tmp/src
gcp: ./src is a directory — use -r to copy directories

# Error: source doesn't exist
$ gcp ghost.txt /tmp/ghost.txt
gcp: ghost.txt: no such file or directory
```

---

## Flags Reference

| Flag | What it does |
|---|---|
| `-r` | Recursive — copy a directory and all its contents |
| `--workers N` | Number of concurrent goroutines for directory copy (default: 4) |
| `-f` | Force — overwrite destination if it already exists |

---

## Part 1 — Project Setup

### Step 1 — Create the project

```bash
mkdir gcp
cd gcp
go mod init github.com/<your-username>/gcp
mkdir -p cmd/gcp
touch cmd/gcp/main.go
touch cmd/gcp/main_test.go
```

Structure:
```
gcp/
├── cmd/
│   └── gcp/
│       ├── main.go
│       └── main_test.go
└── go.mod
```

---

### Step 2 — Copy the starter scaffold

Paste this entire block into `cmd/gcp/main.go`. Read every comment before you start filling anything in.

```go
package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// flags holds parsed command-line options.
type flags struct {
	recursive bool // -r: copy directories
	workers   int  // --workers: goroutines for directory copy
	force     bool // -f: overwrite destination if it exists
}

// progress is sent through a channel to report how much of a file has been copied.
type progress struct {
	bytesRead int64 // bytes copied so far
	total     int64 // total file size in bytes
	done      bool  // true when the copy is complete
	err       error // non-nil if something went wrong
}

// copyJob holds one file-copy task for the worker pool.
type copyJob struct {
	src string
	dst string
}

func main() {
	f := parseFlags()

	args := flag.Args()
	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: gcp [flags] <src> <dst>")
		fmt.Fprintln(os.Stderr, "       gcp -r ./mydir ./mydir-backup")
		os.Exit(1)
	}

	src, dst := args[0], args[1]

	if err := run(src, dst, f); err != nil {
		fmt.Fprintln(os.Stderr, "gcp:", err)
		os.Exit(1)
	}
}

// parseFlags registers and parses all command-line flags.
func parseFlags() flags {
	// TODO Step 3: define -r (bool), --workers (int, default 4), -f (bool)
	// TODO Step 3: call flag.Parse()
	// TODO Step 3: return the flags struct
	return flags{workers: 4}
}

// run inspects src and decides whether to copy a file or a directory.
func run(src, dst string, f flags) error {
	// TODO Step 4: use os.Stat(src) to check if src exists — return error if not
	// TODO Step 4: if the source is a directory and -r is false, return a clear error message
	// TODO Step 4: if the source is a directory, call copyDir(src, dst, f)
	// TODO Step 4: otherwise call copyFileWithProgress(src, dst, f)
	return nil
}

// copyFileWithProgress copies a single file and shows a live progress bar.
// It launches a goroutine to do the copying and reads progress from a channel.
func copyFileWithProgress(src, dst string, f flags) error {
	// TODO Step 5: check if dst already exists; if it does and -f is not set, return an error
	// TODO Step 6: get the file size with os.Stat(src) — you need it for the progress bar
	// TODO Step 6: create a progress channel:  ch := make(chan progress)
	// TODO Step 6: launch a goroutine that calls copyChunked(src, dst, ch, totalSize)
	// TODO Step 6: range over ch and call renderProgress(p) for each update
	// TODO Step 6: if any progress update has p.err != nil, return it
	// TODO Step 6: after the channel closes, print the success message

	// For now, just do a plain copy so Step 4 can be tested:
	return copyFilePlain(src, dst)
}

// copyFilePlain is a simple non-concurrent file copy with no progress bar.
// Used as a stepping stone before the goroutine version is implemented.
func copyFilePlain(src, dst string) error {
	// TODO Step 5: open src with os.Open
	// TODO Step 5: defer srcFile.Close()
	// TODO Step 5: create dst with os.Create
	// TODO Step 5: defer dstFile.Close()
	// TODO Step 5: copy with io.Copy(dstFile, srcFile)
	// TODO Step 5: return any error
	return nil
}

// copyChunked copies src → dst in 32KB chunks.
// It sends a progress update after each chunk and a final update when done.
// All communication happens through ch — the caller reads from it.
func copyChunked(src, dst string, ch chan<- progress, total int64) {
	// Step 6 — implement this after copyFilePlain works.
	//
	// Open src, create dst.
	// Create a 32KB buffer: buf := make([]byte, 32*1024)
	// Loop:
	//   n, err := srcFile.Read(buf)
	//   if n > 0: write buf[:n] to dst, add n to bytesRead, send progress{bytesRead, total, false, nil}
	//   if err == io.EOF: break
	//   if err != nil: send progress{err: err}, return
	// Send progress{total, total, done: true, nil}
	// close(ch) is NOT done here — the caller closes the channel or the goroutine just returns
}

// renderProgress prints a live progress bar on the current line using \r.
// Example: [=========>          ] 45%  (1.2 MB / 2.7 MB)
func renderProgress(p progress) {
	// TODO Step 6:
	// 1. Calculate percentage: pct := p.bytesRead * 100 / p.total  (guard against divide by zero)
	// 2. Calculate filled bars: filled := int(p.bytesRead * 20 / p.total)
	// 3. Build bar string: strings.Repeat("=", filled) + ">" + strings.Repeat(" ", 20-filled-1)
	// 4. Print with \r to overwrite the same line:
	//    fmt.Printf("\r[%-20s] %3d%%  (%s / %s)", bar, pct, formatBytes(p.bytesRead), formatBytes(p.total))
	// 5. If p.done: fmt.Println() to move to the next line
}

// copyDir copies a directory tree from src to dst using a worker pool.
// It walks src, creates matching directories in dst, and dispatches
// file copy jobs to a pool of f.workers goroutines.
func copyDir(src, dst string, f flags) error {
	// TODO Step 7: create dst directory with os.MkdirAll(dst, 0755)
	// TODO Step 7: count total files first (walk once) so you can print "Copying N/total"
	// TODO Step 7: create a jobs channel:  jobs := make(chan copyJob)
	// TODO Step 7: declare a WaitGroup
	// TODO Step 7: start f.workers goroutines — each reads from jobs and calls copyFilePlain
	// TODO Step 7: walk src with filepath.WalkDir; for each file, send a copyJob into jobs
	//              for each directory, call os.MkdirAll on the matching dst path
	// TODO Step 7: close(jobs) after the walk finishes
	// TODO Step 7: wg.Wait() to wait for all workers to finish
	// TODO Step 7: print final success message
	return nil
}

// formatBytes returns a human-readable size string.
// 500 → "500 B",  1536 → "1.5 KB",  2097152 → "2.0 MB"
func formatBytes(b int64) string {
	// TODO Step 6: implement KB / MB / GB formatting
	// Hint: if b < 1024 return "N B"; else if b < 1024*1024 return "N.N KB"; etc.
	return fmt.Sprintf("%d B", b)
}

// fileCount returns the number of regular files (not directories) under root.
func fileCount(root string) (int, error) {
	// TODO Step 7: walk root with filepath.WalkDir, count entries where !d.IsDir()
	return 0, nil
}
```

Verify it compiles:

```bash
go build ./cmd/gcp
```

No output = success. The program does nothing yet, but it must compile before you proceed.

> **Common mistake:** `imported and not used`. If you see this, comment out the unused import temporarily. Go refuses to compile with unused imports — this is intentional and forces clean code.

---

### ✅ Checkpoint 1

```bash
go build ./cmd/gcp && echo "✓ compiles"
```

Expected:
```
✓ compiles
```

---

## Part 2 — Core Features

### Step 3 — Parse flags

> **Concept: integer flags and default values**
>
> You already know `flag.Bool`. Integer flags work the same way:
>
> ```go
> workers := flag.Int("workers", 4, "number of worker goroutines")
> flag.Parse()
> fmt.Println(*workers) // 4 by default, or whatever the user passed
> ```
>
> The second argument is the default value. So `--workers` without a value never happens — if the flag is missing, you get `4`.
>
> ```bash
> ./gcp -r src/ dst/              # workers = 4 (default)
> ./gcp -r --workers 8 src/ dst/  # workers = 8
> ```

**Your task:** fill in `parseFlags()`.

1. Define `-r` (bool), `--workers` (int, default 4), `-f` (bool)
2. Call `flag.Parse()`
3. Return the struct

Test that flags parse without crashing:

```bash
go run ./cmd/gcp -h
```

Expected (your descriptions will differ):
```
usage: gcp [flags] <src> <dst>
  -f    overwrite destination if it exists
  -r    copy directories recursively
  --workers int
        number of worker goroutines (default 4)
```

---

### Step 4 — Wire up `run()`

> **Concept: `os.Stat`**
>
> `os.Stat` returns information about a file or directory. If the path doesn't exist, it returns an error.
>
> ```go
> info, err := os.Stat("/tmp/myfile.txt")
> if err != nil {
>     // file doesn't exist, or permission denied, etc.
>     return err
> }
> fmt.Println(info.IsDir())  // true if it's a directory
> fmt.Println(info.Size())   // size in bytes
> ```

**Your task:** fill in `run()`.

1. Call `os.Stat(src)`. If it errors, return it — the error message from `os.Stat` is already human-readable (`stat /bad/path: no such file or directory`).
2. If `info.IsDir()` is true and `f.recursive` is false, return this error:
   ```go
   fmt.Errorf("%s is a directory — use -r to copy directories", src)
   ```
3. If it's a directory, call `copyDir(src, dst, f)`.
4. Otherwise call `copyFileWithProgress(src, dst, f)`.

`copyDir` and `copyFileWithProgress` still don't do anything real — that's fine. The point of this step is that `run()` routes correctly.

```bash
# Should route to copyFileWithProgress (which does nothing yet — no output is OK)
go run ./cmd/gcp go.mod /tmp/go.mod

# Should give the directory error
go run ./cmd/gcp /tmp /tmp/backup
# Expected: gcp: /tmp is a directory — use -r to copy directories

# Should give a not-found error
go run ./cmd/gcp ghost.txt /tmp/ghost.txt
# Expected: gcp: stat ghost.txt: no such file or directory
```

---

### ✅ Checkpoint 2

```bash
# Routing works
go run ./cmd/gcp go.mod /tmp/test-go.mod
go run ./cmd/gcp /tmp /tmp/backup
go run ./cmd/gcp ghost.txt /tmp/ghost.txt
```

Expected outputs:
```
(no output — copy does nothing yet, but no crash)
gcp: /tmp is a directory — use -r to copy directories
gcp: stat ghost.txt: no such file or directory
```

---

### Step 5 — Implement `copyFilePlain`

> **Concept: `os.Open`, `os.Create`, `io.Copy`, and defer**
>
> The three-step pattern for copying a file:
>
> ```go
> src, err := os.Open("input.txt")   // open for reading
> if err != nil { return err }
> defer src.Close()                   // always close, even if we return early
>
> dst, err := os.Create("output.txt") // create for writing (truncates if exists)
> if err != nil { return err }
> defer dst.Close()
>
> _, err = io.Copy(dst, src)          // copies all bytes from src to dst
> return err
> ```
>
> `io.Copy` handles all the buffering internally. It returns the number of bytes copied and any error.
>
> **`defer` runs when the surrounding function returns** — even if it returns due to an error. This guarantees the file is always closed. Forgetting `defer` on file handles is a common resource leak.

**Your task:** fill in `copyFilePlain()`.

Also fill in the destination-exists check in `copyFileWithProgress()`:

```go
// Check if destination already exists
if _, err := os.Stat(dst); err == nil {
    // err == nil means the file EXISTS
    if !f.force {
        return fmt.Errorf("%s already exists — use -f to overwrite", dst)
    }
}
```

Test it:

```bash
echo "hello from gcp" > /tmp/test-source.txt
go run ./cmd/gcp /tmp/test-source.txt /tmp/test-dest.txt
cat /tmp/test-dest.txt
# Expected: hello from gcp

# Test overwrite protection
go run ./cmd/gcp /tmp/test-source.txt /tmp/test-dest.txt
# Expected: gcp: /tmp/test-dest.txt already exists — use -f to overwrite

go run ./cmd/gcp -f /tmp/test-source.txt /tmp/test-dest.txt
# Expected: (no error, file overwritten)
```

---

### ✅ Checkpoint 3

```bash
# Copy a real file
echo "test content" > /tmp/gcp-src.txt
go run ./cmd/gcp /tmp/gcp-src.txt /tmp/gcp-dst.txt
cat /tmp/gcp-dst.txt
# Expected: test content

# Overwrite protection
go run ./cmd/gcp /tmp/gcp-src.txt /tmp/gcp-dst.txt
# Expected: gcp: /tmp/gcp-dst.txt already exists — use -f to overwrite

# Force overwrite
go run ./cmd/gcp -f /tmp/gcp-src.txt /tmp/gcp-dst.txt
# Expected: no error
```

File copying works. No goroutines yet — that's next.

---

### Step 6 — Progress bar with goroutines and channels

This is the most important step in the project. Read the concepts carefully before writing any code.

> **Concept: goroutines**
>
> A goroutine is a lightweight thread managed by the Go runtime. You launch one with the `go` keyword:
>
> ```go
> go doWork() // runs concurrently — returns immediately, doesn't wait
> ```
>
> The main function continues executing right away. The goroutine runs alongside it. If `main` returns before the goroutine finishes, the goroutine is killed — that's a bug.

> **Concept: channels**
>
> Channels are how goroutines communicate. Think of a channel as a pipe: one goroutine puts data in, another takes it out.
>
> ```go
> ch := make(chan int)       // create an unbuffered channel
>
> go func() {
>     ch <- 42               // send — blocks until someone receives
> }()
>
> value := <-ch              // receive — blocks until someone sends
> fmt.Println(value)         // 42
> ```
>
> You can also range over a channel to receive until it's closed:
>
> ```go
> go func() {
>     ch <- 1
>     ch <- 2
>     ch <- 3
>     close(ch) // signal that no more values are coming
> }()
>
> for v := range ch { // receives 1, 2, 3 then loop ends when ch is closed
>     fmt.Println(v)
> }
> ```
>
> **Important:** only the sender should call `close()`. Closing from the receiver, or closing twice, causes a panic.

> **Concept: `\r` (carriage return) for in-place updates**
>
> `\n` moves to a new line. `\r` moves the cursor back to the start of the *current* line — without moving down. This lets you overwrite the same line repeatedly:
>
> ```go
> for i := 0; i <= 100; i++ {
>     fmt.Printf("\rProgress: %d%%", i)
>     time.Sleep(10 * time.Millisecond)
> }
> fmt.Println() // move to next line when done
> ```

**Your task — implement in this order:**

**6a. `formatBytes`** — implement human-readable sizes:

```go
func formatBytes(b int64) string {
    const (
        KB = 1024
        MB = 1024 * KB
        GB = 1024 * MB
    )
    switch {
    case b >= GB:
        return fmt.Sprintf("%.1f GB", float64(b)/GB)
    case b >= MB:
        return fmt.Sprintf("%.1f MB", float64(b)/MB)
    case b >= KB:
        return fmt.Sprintf("%.1f KB", float64(b)/KB)
    default:
        return fmt.Sprintf("%d B", b)
    }
}
```

Test it in isolation:

```go
fmt.Println(formatBytes(500))        // 500 B
fmt.Println(formatBytes(1536))       // 1.5 KB
fmt.Println(formatBytes(2097152))    // 2.0 MB
```

**6b. `renderProgress`** — implement the progress bar:

The bar is 20 characters wide. Given `bytesRead` and `total`, calculate how many `=` characters to fill in:

```
[=========>          ] 45%  (1.2 MB / 2.7 MB)
```

- `filled = int(p.bytesRead * 20 / p.total)` — number of `=` chars
- The `>` goes at position `filled`, unless the bar is 100% full
- The remaining spaces fill the rest of the 20-character width
- Use `fmt.Printf("\r[%-20s] %3d%%  (%s / %s)", bar, pct, ...)` — the `\r` overwrites the same line
- When `p.done` is true, call `fmt.Println()` to move to the next line

**6c. `copyChunked`** — the goroutine that does the actual copy:

```go
func copyChunked(src, dst string, ch chan<- progress, total int64) {
    // ch is a send-only channel (chan<- progress)
    // This goroutine sends updates; the caller receives them

    srcFile, err := os.Open(src)
    if err != nil {
        ch <- progress{err: err}
        return
    }
    defer srcFile.Close()

    dstFile, err := os.Create(dst)
    if err != nil {
        ch <- progress{err: err}
        return
    }
    defer dstFile.Close()

    buf := make([]byte, 32*1024) // 32KB buffer
    var bytesRead int64

    for {
        n, readErr := srcFile.Read(buf)
        if n > 0 {
            _, writeErr := dstFile.Write(buf[:n])
            if writeErr != nil {
                ch <- progress{err: writeErr}
                return
            }
            bytesRead += int64(n)
            ch <- progress{bytesRead: bytesRead, total: total}
        }
        if readErr == io.EOF {
            break
        }
        if readErr != nil {
            ch <- progress{err: readErr}
            return
        }
    }

    ch <- progress{bytesRead: total, total: total, done: true}
}
```

**6d. `copyFileWithProgress`** — wire it all together:

```go
func copyFileWithProgress(src, dst string, f flags) error {
    // destination-exists check (already done in Step 5)

    info, err := os.Stat(src)
    if err != nil {
        return err
    }
    total := info.Size()

    ch := make(chan progress)

    go copyChunked(src, dst, ch, total) // launch goroutine

    for p := range ch { // receive until ch is closed
        if p.err != nil {
            return p.err
        }
        renderProgress(p)
    }

    fmt.Printf("✓ copied %s → %s\n", src, dst)
    return nil
}
```

Wait — there's a problem here. Who closes `ch`? If `copyChunked` never calls `close(ch)`, the `range ch` loop in `copyFileWithProgress` will block forever.

**Your task:** add `close(ch)` at the correct place inside `copyChunked`. It should be called after sending the final `done: true` progress update. Look at the code — where is the right place?

Test with a larger file so you can actually see the progress bar:

```bash
# Create a 10MB test file
dd if=/dev/urandom of=/tmp/bigfile.bin bs=1M count=10

go run ./cmd/gcp /tmp/bigfile.bin /tmp/bigfile-copy.bin
```

Expected output (updating in place):
```
[=========>          ] 47%  (4.7 MB / 10.0 MB)
```
Then when done:
```
[====================] 100%  (10.0 MB / 10.0 MB)
✓ copied /tmp/bigfile.bin → /tmp/bigfile-copy.bin
```

> **Common mistake 1:** Goroutine leaks. If `copyChunked` hits an error and returns without closing `ch`, the `range ch` loop in `copyFileWithProgress` blocks forever and your program hangs. Make sure every early return in `copyChunked` either closes `ch` or is guaranteed to eventually be followed by a close. The cleanest approach: `defer close(ch)` at the top of `copyChunked`.
>
> **Common mistake 2:** `\r` not working visually. This only works in a real terminal. If you're running in a VS Code integrated terminal and it's not working, try running in a proper terminal outside VS Code.
>
> **Common mistake 3:** Forgetting that `chan<- progress` is a send-only channel. You can't receive from it. The `ch` you create in `copyFileWithProgress` is a `chan progress` (bidirectional). When you pass it to `copyChunked`, Go automatically narrows it to `chan<- progress`. This is intentional — the goroutine should only ever send.

---

### ✅ Checkpoint 4

```bash
# Progress bar on a large file
dd if=/dev/urandom of=/tmp/bigfile.bin bs=1M count=10 2>/dev/null
go run ./cmd/gcp /tmp/bigfile.bin /tmp/bigfile-copy.bin
# Expected: live progress bar, then success message

# Verify the copy is byte-for-byte identical
md5sum /tmp/bigfile.bin /tmp/bigfile-copy.bin
# Expected: both lines show the same hash

# Small file (progress bar will flash and finish instantly — that's fine)
go run ./cmd/gcp go.mod /tmp/go.mod.copy
```

---

### Step 7 — Directory copy with a worker pool

> **Concept: `sync.WaitGroup`**
>
> When you launch multiple goroutines, `WaitGroup` lets you wait for all of them to finish:
>
> ```go
> var wg sync.WaitGroup
>
> for i := 0; i < 3; i++ {
>     wg.Add(1)          // increment counter before launching
>     go func(id int) {
>         defer wg.Done() // decrement counter when this goroutine finishes
>         fmt.Println("worker", id, "done")
>     }(i)
> }
>
> wg.Wait() // blocks here until the counter reaches zero
> fmt.Println("all workers finished")
> ```

> **Concept: worker pool (bounded concurrency)**
>
> You want N goroutines running at a time — not one per file (which could be thousands) and not one at a time (which is sequential). The pattern: create a channel of jobs, launch N workers that each read from it.
>
> ```go
> jobs := make(chan string, 10) // buffered channel — holds up to 10 jobs
>
> var wg sync.WaitGroup
> for i := 0; i < 4; i++ { // 4 workers
>     wg.Add(1)
>     go func() {
>         defer wg.Done()
>         for job := range jobs { // each worker reads jobs until channel is closed
>             process(job)
>         }
>     }()
> }
>
> // Send jobs into the channel
> for _, job := range jobList {
>     jobs <- job
> }
> close(jobs) // tell workers: no more jobs coming
>
> wg.Wait() // wait for all workers to finish their current job
> ```
>
> `close(jobs)` causes the `range jobs` loop in each worker to exit when the channel is drained. Without it, all workers block forever waiting for a job that never comes.

> **Concept: `filepath.WalkDir`**
>
> Recursively walks a directory tree, calling a function for each entry:
>
> ```go
> filepath.WalkDir("./src", func(path string, d fs.DirEntry, err error) error {
>     if err != nil {
>         return err // stop walking on error
>     }
>     fmt.Println(path) // full path to this entry
>     fmt.Println(d.IsDir())
>     return nil // return nil to continue walking
> })
> ```
>
> `path` is the full path from the root you passed in (e.g., `./src/handlers/auth.go`).
> `d` is the directory entry (same as from `os.ReadDir`).

**Your task:** fill in `copyDir()` and `fileCount()`.

Implement `fileCount` first — it counts how many files (not directories) are under `root`. You'll use this to print `Copying 3/24`.

Then implement `copyDir`:

1. Create the destination directory: `os.MkdirAll(dst, 0755)`
2. Count total files with `fileCount(src)`
3. Create a jobs channel: `jobs := make(chan copyJob, f.workers)`
4. Declare a `sync.WaitGroup`
5. Launch `f.workers` goroutines. Each one:
   - `defer wg.Done()`
   - ranges over `jobs`
   - calls `copyFilePlain(job.src, job.dst)` for each job
   - prints `Copying N/total: filename` (use a counter and `sync.Mutex` to protect it)
6. Walk `src` with `filepath.WalkDir`:
   - For directories: compute the matching path under `dst`, call `os.MkdirAll`
   - For files: compute `src` and `dst` paths, send a `copyJob` into `jobs`
   - Hint: use `filepath.Rel(src, path)` to get the relative path, then `filepath.Join(dst, rel)` to build the destination
7. `close(jobs)` after the walk finishes
8. `wg.Wait()`
9. Print success: `fmt.Printf("✓ copied %d files\n", total)`

Test it:

```bash
go run ./cmd/gcp -r ./cmd /tmp/cmd-backup
```

Expected output:
```
Copying 1/2: main.go
Copying 2/2: main_test.go
✓ copied 2 files
```

Verify the contents match:
```bash
diff -r ./cmd /tmp/cmd-backup
# No output = identical
```

Try with different worker counts:

```bash
go run ./cmd/gcp -r --workers 1 ./cmd /tmp/cmd-backup2
go run ./cmd/gcp -r --workers 8 ./cmd /tmp/cmd-backup3
```

Both should produce identical results — the worker count only affects speed, not correctness.

> **Common mistake 1:** Closing `jobs` inside the walk function instead of after it returns. The walk must finish before you close the channel.
>
> **Common mistake 2:** Race condition on the counter used for "Copying N/total". If multiple goroutines increment the same `int` without a mutex, you'll see corrupted output. Use `sync.Mutex`:
>
> ```go
> var mu sync.Mutex
> var count int
> // inside the goroutine:
> mu.Lock()
> count++
> current := count
> mu.Unlock()
> fmt.Printf("Copying %d/%d: %s\n", current, total, filepath.Base(job.src))
> ```
>
> **Common mistake 3:** `filepath.Rel` fails if src and path aren't in the same tree. Make sure you're passing the walk root as the first argument to `filepath.Rel`.

---

### ✅ Checkpoint 5

```bash
# Single file with progress
dd if=/dev/urandom of=/tmp/big.bin bs=1M count=5 2>/dev/null
go run ./cmd/gcp /tmp/big.bin /tmp/big-copy.bin
# Expected: progress bar, then success

# Directory copy
go run ./cmd/gcp -r ./cmd /tmp/cmd-copy
diff -r ./cmd /tmp/cmd-copy
# Expected: no diff output (identical)

# Missing -r on directory
go run ./cmd/gcp ./cmd /tmp/cmd-copy2
# Expected: gcp: ./cmd is a directory — use -r to copy directories

# Overwrite protection
go run ./cmd/gcp /tmp/big.bin /tmp/big-copy.bin
# Expected: gcp: /tmp/big-copy.bin already exists — use -f to overwrite

go run ./cmd/gcp -f /tmp/big.bin /tmp/big-copy.bin
# Expected: progress bar, then success
```

---

## Part 3 — Tests

### Step 8 — Write tests

Open `cmd/gcp/main_test.go`.

**Test 1: `formatBytes`**

```go
func TestFormatBytes(t *testing.T) {
    tests := []struct {
        name  string
        input int64
        want  string
    }{
        {"bytes", 500, "500 B"},
        {"kilobytes", 1536, "1.5 KB"},
        {"megabytes", 2097152, "2.0 MB"},
        {"zero", 0, "0 B"},
        // TODO: add a GB case
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := formatBytes(tt.input)
            if got != tt.want {
                t.Errorf("formatBytes(%d) = %q, want %q", tt.input, got, tt.want)
            }
        })
    }
}
```

**Test 2: `copyFilePlain`** — copy a real file and verify contents

```go
func TestCopyFilePlain(t *testing.T) {
    // Create a temp source file
    src, err := os.CreateTemp("", "gcp-src-*.txt")
    if err != nil {
        t.Fatal(err)
    }
    defer os.Remove(src.Name())

    content := "hello from gcp test"
    if _, err := src.WriteString(content); err != nil {
        t.Fatal(err)
    }
    src.Close()

    // Copy to a temp destination
    dst, err := os.CreateTemp("", "gcp-dst-*.txt")
    if err != nil {
        t.Fatal(err)
    }
    dst.Close()
    defer os.Remove(dst.Name())

    if err := copyFilePlain(src.Name(), dst.Name()); err != nil {
        t.Fatalf("copyFilePlain returned error: %v", err)
    }

    // Read and verify destination
    got, err := os.ReadFile(dst.Name())
    if err != nil {
        t.Fatal(err)
    }
    if string(got) != content {
        t.Errorf("dst content = %q, want %q", string(got), content)
    }
}
```

**Test 3: `copyDir`** — create a real temp directory and verify the copy

```go
func TestCopyDir(t *testing.T) {
    // Create a temp source directory with a few files
    src := t.TempDir()
    if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("file a"), 0644); err != nil {
        t.Fatal(err)
    }
    if err := os.WriteFile(filepath.Join(src, "b.txt"), []byte("file b"), 0644); err != nil {
        t.Fatal(err)
    }
    subdir := filepath.Join(src, "subdir")
    if err := os.MkdirAll(subdir, 0755); err != nil {
        t.Fatal(err)
    }
    if err := os.WriteFile(filepath.Join(subdir, "c.txt"), []byte("file c"), 0644); err != nil {
        t.Fatal(err)
    }

    dst := t.TempDir()
    f := flags{workers: 2}

    if err := copyDir(src, dst, f); err != nil {
        t.Fatalf("copyDir returned error: %v", err)
    }

    // Verify all files were copied
    for _, file := range []string{"a.txt", "b.txt", filepath.Join("subdir", "c.txt")} {
        dstPath := filepath.Join(dst, file)
        if _, err := os.Stat(dstPath); err != nil {
            t.Errorf("expected file %s to exist in dst: %v", file, err)
        }
    }
}
```

> **Note:** `t.TempDir()` creates a temporary directory that is automatically deleted when the test finishes. Use it instead of `os.MkdirTemp` + manual cleanup.

Run with the race detector — it will catch any unsynchronized access to shared variables in your worker pool:

```bash
go test -race -v ./...
```

All tests must pass. If the race detector reports a data race, it means two goroutines are reading/writing the same variable without a mutex.

---

### ✅ Checkpoint 6

```bash
go test -race -v ./...
```

Expected:
```
=== RUN   TestFormatBytes
--- PASS: TestFormatBytes (0.00s)
=== RUN   TestCopyFilePlain
--- PASS: TestCopyFilePlain (0.00s)
=== RUN   TestCopyDir
--- PASS: TestCopyDir (0.00s)
PASS
ok  	github.com/<your-username>/gcp/cmd/gcp
```

If you see `DATA RACE`, read the output — it tells you exactly which lines are racing and from which goroutines.

---

## Part 4 — GitHub, CI, and Releases

### Step 9 — Push to GitHub

Add `.gitignore`:
```
gcp
dist/
*.out
*.bin
```

Add `README.md`:
```markdown
# gcp

A reimplementation of the `cp` command with concurrent directory copy and a live progress bar.

## Install

Download the latest binary for your OS from the [Releases](../../releases) page.

## Usage

    gcp [flags] <src> <dst>

**Flags:**

    -r             Copy directories recursively
    --workers N    Number of goroutines for directory copy (default: 4)
    -f             Force overwrite of destination

## Examples

    gcp photo.jpg /tmp/photo.jpg          # copy with progress bar
    gcp -r ./src ./src-backup             # directory copy, 4 workers
    gcp -r --workers 8 ./src ./src-backup # directory copy, 8 workers
    gcp -f file.txt /tmp/file.txt         # force overwrite

## Build from source

    go build ./cmd/gcp
```

Push:
```bash
git init
git add .
git commit -m "feat: initial gcp implementation"
gh repo create gcp --public --source=. --push
```

---

### Step 10 — CI and goreleaser

**CI workflow** — create `.github/workflows/ci.yml`:

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
      - name: Vet
        run: go vet ./...
      - name: Test
        run: go test -race ./...
      - name: Build
        run: go build ./cmd/gcp
```

**goreleaser** — create `.goreleaser.yaml`:

```yaml
version: 2

before:
  hooks:
    - go mod tidy
    - go test ./...

builds:
  - id: gcp
    main: ./cmd/gcp
    binary: gcp
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - windows
      - darwin
    goarch:
      - amd64
      - arm64

archives:
  - formats:
      - tar.gz
    name_template: "{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}"
    format_overrides:
      - goos: windows
        formats:
          - zip

checksum:
  name_template: "checksums.txt"
```

**Release workflow** — create `.github/workflows/release.yml`:

```yaml
name: Release

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
      - uses: goreleaser/goreleaser-action@v6
        with:
          version: latest
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

Test locally, commit, and release:

```bash
goreleaser release --snapshot --clean   # local test
git add .
git commit -m "chore: add CI and goreleaser"
git push
git tag v1.0.0
git push origin v1.0.0
```

Watch the Actions tab. When the release workflow finishes, check the Releases page.

---

## Final Checklist

- [ ] `gcp src dst` copies a single file with a live progress bar
- [ ] `gcp -r src/ dst/` copies a directory recursively
- [ ] `--workers N` controls the number of concurrent goroutines
- [ ] `-f` allows overwriting an existing destination
- [ ] Running without `-r` on a directory gives a clear error
- [ ] Non-existent source gives a clear error
- [ ] `diff -r original/ copy/` shows no differences after a directory copy
- [ ] `go test -race ./...` passes with no data races
- [ ] Tests cover `formatBytes`, `copyFilePlain`, and `copyDir`
- [ ] CI is green on GitHub Actions
- [ ] `v1.0.0` is published on GitHub Releases with binaries for Linux, macOS, Windows

---

## Packages Used

| Package | Used for |
|---|---|
| [`os`](https://pkg.go.dev/os) | `Open`, `Create`, `Stat`, `MkdirAll`, `Remove`, `ReadFile`, `WriteFile` |
| [`io`](https://pkg.go.dev/io) | `Copy`, `EOF` |
| [`io/fs`](https://pkg.go.dev/io/fs) | `DirEntry` type in `WalkDir` callback |
| [`path/filepath`](https://pkg.go.dev/path/filepath) | `WalkDir`, `Join`, `Rel`, `Base` |
| [`sync`](https://pkg.go.dev/sync) | `WaitGroup`, `Mutex` |
| [`flag`](https://pkg.go.dev/flag) | `Bool`, `Int`, `Parse`, `Args` |
| [`fmt`](https://pkg.go.dev/fmt) | `Printf`, `Fprintf`, `Fprintln`, `Sprintf` |
| [`strings`](https://pkg.go.dev/strings) | `Repeat` (for the progress bar) |

---

## When You're Stuck

The most common problems in this project:

1. **Program hangs** — a goroutine is blocked trying to send on a channel nobody is reading, or receive from a channel nobody closed. Add `fmt.Println("debug: before send")` / `fmt.Println("debug: after send")` to find where it's stuck.

2. **Data race detected** — two goroutines touching the same variable. Look at which variable the race detector names and add a `sync.Mutex` around it.

3. **Progress bar not showing** — make sure you're printing to stdout (not stderr) and that your terminal supports `\r`. Try a 100MB file if a small file finishes too fast to see.

4. **Copied files are empty** — check that you're calling `dstFile.Flush()` or that `defer dstFile.Close()` is in place. `os.Create` truncates the file, but the writes may be buffered.

After 30 minutes on the same problem, reach out with: the exact error or behavior, what you've tried, and what you think is causing it.
