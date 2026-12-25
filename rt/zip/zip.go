// Package zip is Geer's zip module: archives, and data that takes less room.
package zip

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"geer/rt"
)

// A small archive can hold an endless file. These are the most Geer unpacks, in memory
// and onto the disk.
var (
	most_in_memory int64 = 1 << 30
	most_on_disk   int64 = 10 << 30
)

func open(path string) *zip.ReadCloser {
	z, err := zip.OpenReader(path)
	if err != nil {
		var missing *fs.PathError
		if errors.As(err, &missing) {
			rt.FileFail(path, err)
		}
		rt.Fail("bad-zip", rt.ShowIn(path))
	}
	return z
}

func List(path string) *rt.List[string] {
	z := open(path)
	defer z.Close()
	names := []string{}
	for _, f := range z.File {
		if !f.FileInfo().IsDir() {
			names = append(names, f.Name)
		}
	}
	return &rt.List[string]{V: names}
}

func Read(path, name string) rt.Bytes {
	z := open(path)
	defer z.Close()
	for _, f := range z.File {
		if f.Name != name || f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 > uint64(most_in_memory) {
			rt.Fail("zip-big", rt.ShowIn(name))
		}
		in, err := f.Open()
		if err != nil {
			rt.Fail("bad-zip", rt.ShowIn(path))
		}
		defer in.Close()
		b, err := io.ReadAll(in)
		if err != nil {
			rt.Fail("bad-zip", rt.ShowIn(path))
		}
		return rt.Bytes(b)
	}
	rt.Fail("zip-missing", rt.ShowIn(path), rt.ShowIn(name))
	return ""
}

// Extract looks at every name before it writes anything. A name like ../../autorun.bat
// must not leave the folder, and nothing that is already there gets replaced.
func Extract(path, folder string) {
	z := open(path)
	defer z.Close()
	total := uint64(0)
	for _, f := range z.File {
		mode := f.FileInfo().Mode()
		odd := strings.Contains(f.Name, `\`) || runtime.GOOS == "windows" && strings.Contains(f.Name, ":")
		if odd || !filepath.IsLocal(filepath.FromSlash(f.Name)) || !mode.IsDir() && !mode.IsRegular() {
			rt.Fail("zip-outside", rt.ShowIn(f.Name))
		}
		if total += f.UncompressedSize64; f.UncompressedSize64 > uint64(most_on_disk) || total > uint64(most_on_disk) {
			rt.Fail("zip-big", rt.ShowIn(path))
		}
		if !mode.IsDir() {
			if to := filepath.Join(folder, filepath.FromSlash(f.Name)); rt.FileExists(to) {
				rt.Fail("file-exists", rt.ShowIn(to))
			}
		}
	}
	rt.FileMakeFolder(folder)
	for _, f := range z.File {
		to := filepath.Join(folder, filepath.FromSlash(f.Name))
		if f.FileInfo().IsDir() {
			rt.FileMakeFolder(to)
			continue
		}
		rt.FileMakeFolder(filepath.Dir(to))
		extract_one(path, f, to)
	}
}

func extract_one(path string, f *zip.File, to string) {
	in, err := f.Open()
	if err != nil {
		rt.Fail("bad-zip", rt.ShowIn(path))
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		rt.FileFail(to, err)
	}
	rt.Wait(func() { _, err = io.Copy(out, in) })
	close_err := out.Close()
	if err != nil {
		os.Remove(to) // only half of it arrived
		if errors.Is(err, zip.ErrChecksum) || errors.Is(err, zip.ErrFormat) || errors.Is(err, io.ErrUnexpectedEOF) {
			rt.Fail("bad-zip", rt.ShowIn(path))
		}
		rt.FileFail(to, err)
	}
	if close_err != nil {
		rt.FileFail(to, close_err)
	}
}

// Create packs files and whole folders. An archive that is already there stays as it is.
func Create(path string, sources *rt.List[string]) {
	type entry struct{ name, from string }
	var entries []entry
	seen := map[string]bool{}
	add := func(name, from string) {
		if seen[name] {
			rt.Fail("zip-twice", rt.ShowIn(name))
		}
		seen[name] = true
		entries = append(entries, entry{name, from})
	}
	for _, source := range sources.V {
		full, err := filepath.Abs(source)
		if err == nil && !rt.FileIsFolder(full) {
			rt.FileSize(source) // says what is wrong when it isn't there
			add(filepath.Base(full), source)
			continue
		}
		for _, from := range rt.FileWalk(source).V {
			inside, err := filepath.Rel(source, from)
			if err != nil {
				rt.FileFail(from, err)
			}
			add(filepath.ToSlash(filepath.Join(filepath.Base(full), inside)), from)
		}
	}
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		rt.FileFail(path, err)
	}
	done := false
	defer func() {
		if !done {
			out.Close()
			os.Remove(path)
		}
	}()
	z := zip.NewWriter(out)
	for _, e := range entries {
		if err := pack_one(z, e.name, e.from); err != nil {
			rt.FileFail(e.from, err)
		}
	}
	if err := errors.Join(z.Close(), out.Close()); err != nil {
		rt.FileFail(path, err)
	}
	done = true
}

func pack_one(z *zip.Writer, name, from string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	head, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	head.Name, head.Method = name, zip.Deflate
	to, err := z.CreateHeader(head)
	if err != nil {
		return err
	}
	rt.Wait(func() { _, err = io.Copy(to, in) })
	return err
}

// Pack makes data smaller, in the gzip format.
func Pack(data string) rt.Bytes {
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	io.WriteString(z, data) // a buffer never fails
	z.Close()
	return rt.Bytes(b.String())
}

func Unpack(data rt.Bytes) rt.Bytes {
	z, err := gzip.NewReader(strings.NewReader(string(data)))
	if err != nil {
		rt.Fail("bad-pack")
	}
	var b strings.Builder
	n, err := io.CopyN(&b, z, most_in_memory+1)
	if n > most_in_memory {
		rt.Fail("zip-big", "gzip")
	}
	if err != io.EOF {
		rt.Fail("bad-pack")
	}
	return rt.Bytes(b.String())
}
