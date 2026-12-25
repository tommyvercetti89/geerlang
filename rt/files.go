package rt

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// held is true when another program on Windows has the file open.
func held(err error) bool {
	return runtime.GOOS == "windows" && (errors.Is(err, syscall.Errno(32)) || errors.Is(err, syscall.Errno(33)))
}

func file_fail(path string, err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		here, _ := os.Getwd()
		Fail("file-missing", ShowIn(path), here)
	case errors.Is(err, fs.ErrPermission) || held(err):
		Fail("file-denied", ShowIn(path))
	case errors.Is(err, fs.ErrExist):
		Fail("file-exists", ShowIn(path))
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	Fail("file-other", ShowIn(path), err)
}

// FileFail is file_fail for the other parts of the engine.
func FileFail(path string, err error) { file_fail(path, err) }

func FileRead(path string) string {
	b, err := os.ReadFile(path)
	file_fail(path, err)
	return strings.TrimPrefix(string(b), "\ufeff")
}

func FileWrite(path, content string) { file_fail(path, os.WriteFile(path, []byte(content), 0o644)) }

func FileAppend(path, content string) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	file_fail(path, err)
	_, err = f.WriteString(content)
	if close_err := f.Close(); err == nil {
		err = close_err
	}
	file_fail(path, err)
}

func FileLines(path string) *List[string] { return Lines(FileRead(path)) }

func FileExists(path string) bool { _, err := os.Stat(path); return err == nil }

func FileIsFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func FileSize(path string) int64 {
	info, err := os.Stat(path)
	file_fail(path, err)
	return info.Size()
}

// FileChanged is when a file was last written, in the seconds of time.now.
func FileChanged(path string) float64 {
	info, err := os.Stat(path)
	file_fail(path, err)
	return float64(info.ModTime().UnixMilli()) / 1000
}

// FileTempFolder makes a new, empty folder for things nobody needs for long.
func FileTempFolder() string {
	path, err := os.MkdirTemp("", "geer-")
	file_fail(path, err)
	return path
}

// FileDelete removes one file or one empty folder. Never a whole tree.
func FileDelete(path string) { file_fail(path, os.Remove(path)) }

func FileList(path string) *List[string] {
	entries, err := os.ReadDir(path)
	file_fail(path, err)
	r := make([]string, len(entries))
	for i, e := range entries {
		r[i] = e.Name()
	}
	return &List[string]{r}
}

// FileWalk lists every file below a folder.
func FileWalk(path string) *List[string] {
	r := []string{}
	err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == path {
				return err
			}
			return nil
		}
		if !d.IsDir() {
			r = append(r, p)
		}
		return nil
	})
	file_fail(path, err)
	return &List[string]{r}
}

func FileMakeFolder(path string) { file_fail(path, os.MkdirAll(path, 0o755)) }

// FileMove refuses to replace a file that is already there.
func FileMove(from, to string) {
	_, err := os.Lstat(from)
	file_fail(from, err)
	if _, err := os.Lstat(to); err == nil {
		Fail("file-exists", ShowIn(to))
	}
	if os.Rename(from, to) == nil {
		return
	}
	if FileIsFolder(from) {
		file_fail(from, os.Rename(from, to))
	}
	FileCopy(from, to)
	file_fail(from, os.Remove(from))
}

func FileCopy(from, to string) {
	src, err := os.Open(from)
	file_fail(from, err)
	defer src.Close()
	dst, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	file_fail(to, err)
	_, err = io.Copy(dst, src)
	if close_err := dst.Close(); err == nil {
		err = close_err
	}
	file_fail(to, err)
}

func FileName(path string) string   { return filepath.Base(path) }
func FileFolder(path string) string { return filepath.Dir(path) }

// FileKind is the extension in lower case and without the dot: "jpg".
func FileKind(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

func FileJoin(a, b string) string { return filepath.Join(a, b) }

var started = time.Now()

func Now() float64 { return float64(time.Now().UnixMilli()) / 1000 }

// Timer counts seconds since the program started.
func Timer() float64 { return time.Since(started).Seconds() }

func Sleep(seconds float64) {
	out.Flush()
	Wait(func() { time.Sleep(time.Duration(seconds * float64(time.Second))) })
}

func Date() string  { return time.Now().Format("2006-01-02") }
func Clock() string { return time.Now().Format("15:04:05") }
func Year() int64   { return int64(time.Now().Year()) }
func Month() int64  { return int64(time.Now().Month()) }
func Day() int64    { return int64(time.Now().Day()) }
