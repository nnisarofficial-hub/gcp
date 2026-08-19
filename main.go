package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type flags struct {
	recursive bool
	workers   int
	force     bool
}

type progress struct {
	bytesRead int64
	total     int64
	done      bool
	err       error
}

type copyJob struct {
	srcPath string
	dstPath string
}

func main() {
	f := parseFlags()
	args := flag.Args()
	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: gcp [flags] <src> <dst>")
		fmt.Fprintln(os.Stderr, "gcp -r ./mydir ./mydir-backup")
		os.Exit(1)
	}
	src, dst := args[0], args[1]
	if err := run(src, dst, f); err != nil {
		fmt.Fprintln(os.Stderr, "gcp:", err)
		os.Exit(1)
	}
}

func parseFlags() flags {
	var (
		rFlag = flag.Bool("r", false, "Copy directories")
		wFlag = flag.Int("w", 4, "Goroutines for directory copy")
		fFlag = flag.Bool("f", false, "Overwrite destination if it exists")
	)
	flag.Parse()
	return flags{
		recursive: *rFlag,
		workers:   *wFlag,
		force:     *fFlag,
	}
}

func run(src, dst string, f flags) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("error or path does not exist: %w", err)
	}
	if !f.recursive && info.IsDir() {
		return fmt.Errorf("source is a directory, use -r to copy directories")
	}
	if info.IsDir() {
		err := copyDir(src, dst, f)
		if err != nil {
			return fmt.Errorf("error while copying directory: %w", err)
		}
	} else {
		err := copyFileWithProgress(src, dst, f)
		if err != nil {
			return fmt.Errorf("error while copying file: %w", err)
		}
	}
	return nil
}

func copyFileWithProgress(src, dst string, f flags) error {
	_, err := os.Stat(dst)
	if !f.force && err == nil {
		return fmt.Errorf("file already exists")
	}
	fileInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("error while reading file metadata: %w", err)
	}
	totalSize := fileInfo.Size()

	ch := make(chan progress)

	go func() {
		copyChunked(src, dst, ch, totalSize)
		close(ch)
	}()

	for p := range ch {
		renderProgress(p)
		if p.err != nil {
			return fmt.Errorf("copy failed: %w", p.err)
		}
	}
	fmt.Printf("✓ copied %s → %s\n", src, dst)
	return nil
}

func copyFilePlain(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()
	dstFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("failed to copy data: %w", err)
	}
	return nil
}

func copyChunked(src, dst string, ch chan<- progress, total int64) {
	srcFile, err := os.Open(src)
	if err != nil {
		ch <- progress{err: fmt.Errorf("failed to open source: %w", err)}
		return
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		ch <- progress{err: fmt.Errorf("failed to create destination: %w", err)}
		return
	}
	defer dstFile.Close()

	buf := make([]byte, 32*1024)
	var bytesRead int64

	for {
		n, readErr := srcFile.Read(buf)
		if n > 0 {
			_, writeErr := dstFile.Write(buf[:n])
			if writeErr != nil {
				ch <- progress{err: fmt.Errorf("failed to write data: %w", writeErr)}
				return
			}
			bytesRead += int64(n)
			ch <- progress{bytesRead: bytesRead, total: total, done: false, err: nil}
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			ch <- progress{err: fmt.Errorf("failed to read data: %w", readErr)}
			return
		}
	}

	ch <- progress{bytesRead: total, total: total, done: true, err: nil}
}

func renderProgress(p progress) {
	if p.total <= 0 {
		p.total = 1
	}
	pct := p.bytesRead * 100 / p.total
	filled := int(p.bytesRead * 20 / p.total)
	if filled > 20 {
		filled = 20
	}
	var bar string
	if filled == 20 {
		bar = strings.Repeat("=", 20)
	} else {
		bar = strings.Repeat("=", filled) + ">" + strings.Repeat(" ", 20-filled-1)
	}
	fmt.Printf("\r[%-20s] %3d%%  (%s / %s)", bar, pct, formatBytes(p.bytesRead), formatBytes(p.total))
	if p.done {
		fmt.Println()
	}
}

func copyDir(src, dst string, f flags) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return fmt.Errorf("failed to create destination dir: %w", err)
	}
	var totalFiles int64
	var totalBytes int64
	_ = filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			totalFiles++
			if info, err := d.Info(); err == nil {
				totalBytes += info.Size()
			}
		}
		return nil
	})

	jobs := make(chan copyJob, f.workers*2)
	var wg sync.WaitGroup
	for i := 0; i < f.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if err := copyFilePlain(job.srcPath, job.dstPath); err != nil {
					fmt.Printf("\nError copying %s: %v\n", job.srcPath, err)
				}
			}
		}()
	}
	walkErr := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		targetPath := filepath.Join(dst, rel)

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0755)
		}
		jobs <- copyJob{
			srcPath: path,
			dstPath: targetPath,
		}
		return nil
	})
	close(jobs)
	wg.Wait()

	if walkErr != nil {
		return fmt.Errorf("error walking directory: %w", walkErr)
	}
	fmt.Printf("\nSuccessfully copied %d files (%s) to %s\n", totalFiles, formatBytes(totalBytes), dst)
	return nil
}

func formatBytes(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	divides := []string{"KB", "MB", "GB", "TB"}
	unit := 1024.0
	value := float64(b) / unit
	for _, suffix := range divides {
		if value < 1024.0 || suffix == "TB" {
			return fmt.Sprintf("%.1f %s", value, suffix)
		}
		value /= unit
	}
	return fmt.Sprintf("%.1f TB", value)
}

func fileCount(root string) (int, error) {
	var count int
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			count++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}
