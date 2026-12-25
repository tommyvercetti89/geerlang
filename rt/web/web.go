// Package web is Geer's web module.
package web

import (
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"geer/rt"
)

const agent = "geer/0.5"

var client = &http.Client{Timeout: 30 * time.Second}

func full(url string) string {
	if !strings.Contains(url, "://") {
		return "https://" + url
	}
	return url
}

func send(method, url, body, kind string) *http.Response {
	rt.Flush()
	req, err := http.NewRequest(method, full(url), strings.NewReader(body))
	if err != nil {
		rt.Fail("web-reach", url)
	}
	req.Header.Set("User-Agent", agent)
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	var res *http.Response
	rt.Wait(func() { res, err = client.Do(req) })
	if err != nil {
		rt.Fail("web-reach", url)
	}
	return res
}

func good(res *http.Response, url string) *http.Response {
	if res.StatusCode >= 400 {
		res.Body.Close()
		rt.Fail("web-status", url, res.Status)
	}
	return res
}

func read(res *http.Response, url string) string {
	defer res.Body.Close()
	var b []byte
	var err error
	rt.Wait(func() { b, err = io.ReadAll(res.Body) })
	if err != nil {
		rt.Fail("web-reach", url)
	}
	return string(b)
}

func Get(url string) string { return read(good(send("GET", url, "", ""), url), url) }

func Post(url, body string) string {
	kind := "text/plain; charset=utf-8"
	if t := strings.TrimSpace(body); strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		kind = "application/json"
	}
	return read(good(send("POST", url, body, kind), url), url)
}

func Status(url string) int64 {
	res := send("GET", url, "", "")
	res.Body.Close()
	return int64(res.StatusCode)
}

func Download(url, path string) {
	res := good(send("GET", url, "", ""), url)
	defer res.Body.Close()
	f, err := os.Create(path)
	if err != nil {
		rt.Fail("file-denied", rt.ShowIn(path))
	}
	rt.Wait(func() { _, err = io.Copy(f, res.Body) })
	if close_err := f.Close(); err != nil || close_err != nil {
		rt.Fail("web-reach", url)
	}
}
