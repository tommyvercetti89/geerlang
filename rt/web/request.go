package web

import (
	"io"
	"net/http"
	"strings"
	"time"

	"geer/rt"
	"geer/rt/json"
)

// Result is what came back from web.request, also when the server says no.
type Result struct {
	status  int
	body    string
	headers http.Header
	address string
}

func (r *Result) Status() int64    { return int64(r.status) }
func (r *Result) Text() string     { return r.body }
func (r *Result) Bytes() rt.Bytes  { return rt.Bytes(r.body) }
func (r *Result) Json() rt.Data    { return json.Parse(r.body) }
func (r *Result) Address() string  { return r.address }
func (r *Result) GeerText() string { return "answer " + rt.Show(int64(r.status)) }

func (r *Result) Header(name string) rt.Maybe[string] { return maybe(r.headers.Values(name)) }

func (r *Result) Headers() *rt.Map[string, string] {
	join := func(values []string) string { return strings.Join(values, ", ") }
	return rt.FromMap(r.headers, func(k string) string { return k }, join)
}

// Ask sends any kind of request and waits at most that many seconds. 0 waits forever.
func Ask(method, url string, headers *rt.Map[string, string], body string, seconds float64) *Result {
	if seconds < 0 {
		rt.Fail("negative", rt.FloatText(seconds))
	}
	rt.Flush()
	req, err := http.NewRequest(strings.ToUpper(method), full(url), strings.NewReader(body))
	if err != nil {
		rt.Fail("web-reach", url)
	}
	req.Header.Set("User-Agent", agent)
	if headers != nil {
		for _, k := range rt.Keys(headers).V {
			if v := headers.Get(k); strings.EqualFold(k, "Host") {
				req.Host = v
			} else {
				req.Header.Set(k, v)
			}
		}
	}
	var res *http.Response
	var b []byte
	rt.Wait(func() {
		patient := &http.Client{Timeout: time.Duration(seconds * float64(time.Second))}
		if res, err = patient.Do(req); err == nil {
			b, err = io.ReadAll(res.Body)
			res.Body.Close()
		}
	})
	if err != nil {
		if slow, ok := err.(interface{ Timeout() bool }); ok && slow.Timeout() {
			rt.Fail("web-slow", url, rt.FloatText(seconds))
		}
		rt.Fail("web-reach", url)
	}
	return &Result{res.StatusCode, string(b), res.Header, res.Request.URL.String()}
}
