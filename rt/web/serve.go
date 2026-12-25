package web

import (
	"errors"
	"html"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"geer/rt"
	"geer/rt/json"
	"geer/rt/net"
)

const biggest_body = 10 << 20

// Request is what a visitor asked for.
type Request struct {
	r    *http.Request
	body string
	path string
}

func (r *Request) Method() string   { return r.r.Method }
func (r *Request) Path() string     { return r.path }
func (r *Request) Body() string     { return r.body }
func (r *Request) Json() rt.Data    { return json.Parse(r.body) }
func (r *Request) GeerText() string { return r.r.Method + " " + r.path }

func (r *Request) Address() string { return r.r.RemoteAddr }

func maybe(values []string) rt.Maybe[string] {
	if len(values) == 0 {
		return rt.Maybe[string]{}
	}
	return rt.Maybe[string]{V: values[0], Has: true}
}

func (r *Request) Query(name string) rt.Maybe[string] { return maybe(r.r.URL.Query()[name]) }
func (r *Request) Form(name string) rt.Maybe[string]  { return maybe(r.r.PostForm[name]) }
func (r *Request) Header(name string) rt.Maybe[string] {
	return maybe(r.r.Header.Values(name))
}

func (r *Request) Cookie(name string) rt.Maybe[string] {
	c, err := r.r.Cookie(name)
	if err != nil {
		return rt.Maybe[string]{}
	}
	return rt.Maybe[string]{V: c.Value, Has: true}
}

// Reply is an answer with a status, a kind and extra headers.
type Reply struct {
	status  int
	kind    string
	body    string
	headers *rt.Map[string, string]
}

const plain = "text/plain; charset=utf-8"

func (r *Reply) GeerText() string { return "reply " + strconv.Itoa(r.status) }

func Html(body string) *Reply { return &Reply{200, "text/html; charset=utf-8", body, nil} }
func Json(v any) *Reply       { return &Reply{200, "application/json", rt.ToJson(v), nil} }

func Answer(status int64, body string, headers *rt.Map[string, string]) *Reply {
	if status < 200 || status > 599 {
		rt.Fail("bad-status", status)
	}
	return &Reply{int(status), plain, body, headers}
}

func Redirect(to string) *Reply {
	return &Reply{303, plain, "", rt.NewMap[string, string]().With("Location", to)}
}

func File(name string) *Reply {
	body := rt.FileReadBytes(name)
	kind := mime.TypeByExtension(filepath.Ext(name))
	if kind == "" {
		kind = "application/octet-stream"
	}
	return &Reply{200, kind, string(body), nil}
}

func Escape(s string) string { return html.EscapeString(s) }

// answer turns whatever the handler returned into a reply. Text stays plain text, so
// something a visitor typed can never turn into a page by accident.
func answer(v any) *Reply {
	if inner, has, hollow := rt.Open(v); hollow {
		if !has {
			return &Reply{404, plain, "Not found", nil}
		}
		return answer(inner)
	}
	switch x := v.(type) {
	case *Reply:
		return x
	case string:
		return &Reply{200, plain, x, nil}
	case rt.Bytes:
		return &Reply{200, "application/octet-stream", string(x), nil}
	case struct{}:
		return &Reply{204, "", "", nil}
	}
	return Json(v)
}

// Serve hands every visitor to the handler, each in a task of its own.
func Serve[T any](host string, port int64, handle func(*Request) T) {
	in := net.Listener(host, port)
	rt.Begin()
	rt.Flush()
	server := &http.Server{ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.ContainsAny(r.URL.Path, "\\\x00") {
			http.Error(w, "Bad address", 400)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, biggest_body))
		if err != nil {
			http.Error(w, "Too much data", 413)
			return
		}
		r.Body = io.NopCloser(strings.NewReader(string(body)))
		r.ParseForm()
		// Clean removes every "..", so file.join("public", request.path()) stays inside.
		request := &Request{r, string(body), path.Clean("/" + r.URL.Path)}
		var reply *Reply
		if failed := rt.RunTask(func() { reply = answer(handle(request)); rt.Flush() }); failed != nil {
			rt.Report(failed)
			reply = &Reply{500, plain, "Something went wrong", nil}
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		if reply.kind != "" {
			h.Set("Content-Type", reply.kind)
		}
		if reply.headers != nil {
			for _, k := range rt.Keys(reply.headers).V {
				h.Set(k, reply.headers.Get(k))
			}
		}
		w.WriteHeader(reply.status)
		io.WriteString(w, reply.body)
	})
	var err error
	rt.Wait(func() { err = server.Serve(in) })
	if err != nil && !errors.Is(err, os.ErrClosed) {
		rt.Fail("net-other", err)
	}
}
