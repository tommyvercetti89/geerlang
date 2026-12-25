package main

import "strings"

// Each line is: name | inputs => result | Go code.
// "!" after a name means it changes something, so ignoring its result is fine.
// "=" after a name means it is a value, not a function.
// Letters stand for any type; o must be sortable, k must work as a map key.
const builtin_table = `
input! | => text | rt.Input("")
input! | text => text | rt.Input($1)
len | text => int | rt.TextLen($1)
len | bytes => int | int64(len($1))
len | list<a> => int | int64(len($1.V))
len | map<k,v> => int | $1.Len()
len | data => int | $1.Len()
int | text => int | rt.ParseInt($1)
int | text, int => int | rt.ParseBase($1, $2)
int | int => int | $1
int | float => int | rt.FloatToInt($1)
int | data => int | $1.Int()
number | text => float | rt.ParseNumber($1)
number | float => float | $1
number | data => float | $1.Number()
text | bytes => text | rt.BytesText($1)
text | a => text | rt.Show($1)
bytes | text => bytes | rt.Bytes($1)
bytes | list<int> => bytes | rt.BytesOf($1)
bytes | bytes => bytes | $1
bool | data => bool | $1.Bool()
abs | int => int | rt.AbsInt($1)
abs | float => float | math.Abs($1)
round | int => int | $1
round | float => int | rt.Round($1)
round | float, int => float | rt.RoundTo($1, $2)
min | o, o => o | rt.Min($1, $2)
min | list<o> => o | rt.MinList($1)
max | o, o => o | rt.Max($1, $2)
max | list<o> => o | rt.MaxList($1)
sum | list<int> => int | rt.SumInt($1)
sum | list<float> => float | rt.SumFloat($1)
sort | list<o> => list<o> | rt.Sort($1)
sort | list<a>, fn(a)->o => list<a> | rt.SortBy($1, $2)
reverse | list<a> => list<a> | rt.Reverse($1)
reverse | text => text | rt.ReverseText($1)
append! | list<a>, a => none | $1.Append($2)
insert! | list<a>, int, a => none | rt.Insert($1, $2, $3)
pop! | list<a> => a | rt.Pop($1)
remove! | list<a>, a => none | rt.Remove($1, $2)
remove! | map<k,v>, k => none | rt.RemoveKey($1, $2)
remove_at! | list<a>, int => a | rt.RemoveAt($1, $2)
find | list<a>, a => int | rt.Find($1, $2)
find | text, text => int | rt.TextFind($1, $2)
find | bytes, bytes => int | rt.BytesFind($1, $2)
keys | map<k,v> => list<k> | rt.Keys($1)
keys | data => list<text> | $1.Keys()
values | map<k,v> => list<v> | rt.Values($1)
map | list<a>, fn(a)->b => list<b> | rt.MapList($1, $2)
filter | list<a>, fn(a)->bool => list<a> | rt.Filter($1, $2)
together! | list<a>, fn(a)->b => list<b> | rt.Together($1, $2, 100)
together! | list<a>, fn(a)->b, int => list<b> | rt.Together($1, $2, $3)
start! | fn()->b => task<b> | rt.Start($1)
start! | fn(a)->b, a => task<b> | rt.StartWith($1, $2)
task.wait! | task<a> => a | $1.Wait()
task.done | task<a> => bool | $1.Done()
copy | a => a | rt.Copy($1)
join | list<a>, text => text | rt.Join($1, $2)
split | text, text => list<text> | rt.Split($1, $2)
random | => float | rt.RandomFloat()
random | int, int => int | rt.Random($1, $2)
pick | list<a> => a | rt.Pick($1)
unique | list<a> => list<a> | rt.Unique($1)
shuffle | list<a> => list<a> | rt.Shuffle($1)
fail! | text => z | rt.FailAs[$R]($1)
exit! | => z | rt.ExitAs[$R](0)
exit! | int => z | rt.ExitAs[$R]($1)
error | => text | rt.LastError()

text.upper | text => text | rt.Upper($1)
text.lower | text => text | rt.Lower($1)
text.title | text => text | rt.Title($1)
text.trim | text => text | rt.Trim($1)
text.split | text, text => list<text> | rt.Split($1, $2)
text.join | list<a>, text => text | rt.Join($1, $2)
text.lines | text => list<text> | rt.Lines($1)
text.words | text => list<text> | rt.Words($1)
text.chars | text => list<text> | rt.Chars($1)
text.replace | text, text, text => text | rt.Replace($1, $2, $3)
text.starts_with | text, text => bool | rt.StartsWith($1, $2)
text.ends_with | text, text => bool | rt.EndsWith($1, $2)
text.count | text, text => int | rt.CountText($1, $2)
text.pad_left | text, int => text | rt.PadLeft($1, $2)
text.pad_right | text, int => text | rt.PadRight($1, $2)
text.is_digits | text => bool | rt.IsDigits($1)
text.is_letters | text => bool | rt.IsLetters($1)
text.code | text => int | rt.Code($1)
text.char | int => text | rt.Char($1)
text.fixed | float, int => text | rt.Fixed($1, $2)
text.wrap | text, int => text | rt.WrapText($1, $2)
text.table | list<list<a>> => text | rt.Table($1)
text.hex | int => text | rt.InBase($1, 16)
text.binary | int => text | rt.InBase($1, 2)

bytes.hex | bytes => text | rt.BytesHex($1)
bytes.from_hex | text => bytes | rt.BytesFromHex($1)
bytes.base64 | bytes => text | rt.BytesBase64($1)
bytes.from_base64 | text => bytes | rt.BytesFromBase64($1)
bytes.list | bytes => list<int> | rt.BytesList($1)
bytes.join | list<bytes> => bytes | rt.BytesJoin($1)
bytes.pack | int, int => bytes | rt.Pack($1, $2, true)
bytes.unpack | bytes => int | rt.Unpack($1, true)
bytes.pack_little | int, int => bytes | rt.Pack($1, $2, false)
bytes.unpack_little | bytes => int | rt.Unpack($1, false)
bytes.starts_with | bytes, bytes => bool | rt.StartsWith(string($1), string($2))
bytes.ends_with | bytes, bytes => bool | rt.EndsWith(string($1), string($2))
bytes.dump | bytes => text | rt.BytesDump($1)

file.read | text => text | rt.FileRead($1)
file.read_bytes | text => bytes | rt.FileReadBytes($1)
file.write! | text, bytes => none | rt.FileWrite($1, string($2))
file.append! | text, bytes => none | rt.FileAppend($1, string($2))
file.lines | text => list<text> | rt.FileLines($1)
file.write! | text, text => none | rt.FileWrite($1, $2)
file.append! | text, text => none | rt.FileAppend($1, $2)
file.exists | text => bool | rt.FileExists($1)
file.is_folder | text => bool | rt.FileIsFolder($1)
file.size | text => int | rt.FileSize($1)
file.changed | text => float | rt.FileChanged($1)
file.temp_folder! | => text | rt.FileTempFolder()
file.delete! | text => none | rt.FileDelete($1)
file.list | text => list<text> | rt.FileList($1)
file.walk | text => list<text> | rt.FileWalk($1)
file.make_folder! | text => none | rt.FileMakeFolder($1)
file.move! | text, text => none | rt.FileMove($1, $2)
file.copy! | text, text => none | rt.FileCopy($1, $2)
file.name | text => text | rt.FileName($1)
file.folder | text => text | rt.FileFolder($1)
file.kind | text => text | rt.FileKind($1)
file.join | text, text => text | rt.FileJoin($1, $2)

web.get | text => text | web.Get($1)
web.get_bytes | text => bytes | rt.Bytes(web.Get($1))
web.post! | text, text => text | web.Post($1, $2)
web.status | text => int | web.Status($1)
web.download! | text, text => none | web.Download($1, $2)

web.request! | text, text => answer | web.Ask($1, $2, nil, "", 30)
web.request! | text, text, map<text,text> => answer | web.Ask($1, $2, $3, "", 30)
web.request! | text, text, map<text,text>, text => answer | web.Ask($1, $2, $3, $4, 30)
web.request! | text, text, map<text,text>, bytes => answer | web.Ask($1, $2, $3, string($4), 30)
web.request! | text, text, map<text,text>, text, float => answer | web.Ask($1, $2, $3, $4, $5)
web.request! | text, text, map<text,text>, bytes, float => answer | web.Ask($1, $2, $3, string($4), $5)
answer.status | answer => int | $1.Status()
answer.text | answer => text | $1.Text()
answer.bytes | answer => bytes | $1.Bytes()
answer.json | answer => data | $1.Json()
answer.header | answer, text => maybe<text> | $1.Header($2)
answer.headers | answer => map<text,text> | $1.Headers()
answer.address | answer => text | $1.Address()

web.serve! | int, fn(request)->a => none | web.Serve("127.0.0.1", $1, $2)
web.serve! | text, int, fn(request)->a => none | web.Serve($1, $2, $3)
web.html | text => reply | web.Html($1)
web.json | a => reply | web.Json($1)
web.reply | int, text => reply | web.Answer($1, $2, nil)
web.reply | int, text, map<text,text> => reply | web.Answer($1, $2, $3)
web.redirect | text => reply | web.Redirect($1)
web.file | text => reply | web.File($1)
web.escape | text => text | web.Escape($1)
request.method | request => text | $1.Method()
request.path | request => text | $1.Path()
request.body | request => text | $1.Body()
request.json | request => data | $1.Json()
request.address | request => text | $1.Address()
request.query | request, text => maybe<text> | $1.Query($2)
request.form | request, text => maybe<text> | $1.Form($2)
request.header | request, text => maybe<text> | $1.Header($2)
request.cookie | request, text => maybe<text> | $1.Cookie($2)

regex.test | text, text => bool | regex.Test($1, $2)
regex.find | text, text => maybe<text> | regex.Find($1, $2)
regex.find_all | text, text => list<text> | regex.FindAll($1, $2)
regex.groups | text, text => maybe<list<text>> | regex.Groups($1, $2)
regex.replace | text, text, text => text | regex.Replace($1, $2, $3)
regex.split | text, text => list<text> | regex.Split($1, $2)
regex.escape | text => text | regex.Escape($1)

csv.parse | text => list<list<text>> | csv.Parse($1, ",")
csv.parse | text, text => list<list<text>> | csv.Parse($1, $2)
csv.read | text => list<list<text>> | csv.Read($1, ",")
csv.read | text, text => list<list<text>> | csv.Read($1, $2)
csv.maps | text => list<map<text,text>> | csv.Maps($1, ",")
csv.maps | text, text => list<map<text,text>> | csv.Maps($1, $2)
csv.text | list<list<a>> => text | csv.Text($1, ",")
csv.text | list<list<a>>, text => text | csv.Text($1, $2)
csv.write! | text, list<list<a>> => none | csv.Write($1, $2, ",")
csv.write! | text, list<list<a>>, text => none | csv.Write($1, $2, $3)

zip.list | text => list<text> | zip.List($1)
zip.read | text, text => bytes | zip.Read($1, $2)
zip.extract! | text, text => none | zip.Extract($1, $2)
zip.create! | text, list<text> => none | zip.Create($1, $2)
zip.pack | text => bytes | zip.Pack($1)
zip.pack | bytes => bytes | zip.Pack(string($1))
zip.unpack | bytes => bytes | zip.Unpack($1)

url.encode | text => text | url.Encode($1)
url.decode | text => text | url.Decode($1)
url.parse | text => map<text,text> | url.Parse($1)
url.query | text => map<text,text> | url.Query($1)
url.build | text, map<text,a> => text | url.Build($1, $2)
url.join | text, text => text | url.Join($1, $2)

stats.mean | list<int> => float | stats.Mean($1)
stats.mean | list<float> => float | stats.Mean($1)
stats.median | list<int> => float | stats.Median($1)
stats.median | list<float> => float | stats.Median($1)
stats.variance | list<int> => float | stats.Variance($1)
stats.variance | list<float> => float | stats.Variance($1)
stats.deviation | list<int> => float | stats.Deviation($1)
stats.deviation | list<float> => float | stats.Deviation($1)
stats.percentile | list<int>, float => float | stats.Percentile($1, $2)
stats.percentile | list<float>, float => float | stats.Percentile($1, $2)
stats.correlation | list<int>, list<int> => float | stats.Correlation($1, $2)
stats.correlation | list<int>, list<float> => float | stats.Correlation($1, $2)
stats.correlation | list<float>, list<int> => float | stats.Correlation($1, $2)
stats.correlation | list<float>, list<float> => float | stats.Correlation($1, $2)
stats.count | list<k> => map<k,int> | stats.Count($1)

color.red | a => text | color.Red($1)
color.green | a => text | color.Green($1)
color.yellow | a => text | color.Yellow($1)
color.blue | a => text | color.Blue($1)
color.magenta | a => text | color.Magenta($1)
color.cyan | a => text | color.Cyan($1)
color.gray | a => text | color.Gray($1)
color.bold | a => text | color.Bold($1)
color.underline | a => text | color.Underline($1)

json.parse | text => data | json.Parse($1)
json.text | a => text | rt.ToJson($1)

time.now | => float | rt.Now()
time.timer | => float | rt.Timer()
time.sleep! | float => none | rt.Sleep($1)
time.date | => text | rt.Date()
time.clock | => text | rt.Clock()
time.format | float, text => text | rt.TimeFormat($1, $2)
time.parse | text => float | rt.TimeParse($1)
time.add_days | text, int => text | rt.AddDays($1, $2)
time.days_between | text, text => int | rt.DaysBetween($1, $2)
time.weekday | text => int | rt.Weekday($1)
time.year | => int | rt.Year()
time.month | => int | rt.Month()
time.day | => int | rt.Day()

math.pi= | => float | math.Pi
math.e= | => float | math.E
math.sqrt | float => float | rt.Sqrt($1)
math.sin | float => float | math.Sin($1)
math.cos | float => float | math.Cos($1)
math.tan | float => float | math.Tan($1)
math.asin | float => float | rt.Asin($1)
math.acos | float => float | rt.Acos($1)
math.atan | float => float | math.Atan($1)
math.atan2 | float, float => float | math.Atan2($1, $2)
math.exp | float => float | rt.Exp($1)
math.log | float => float | rt.Log($1)
math.log2 | float => float | rt.Log2($1)
math.log10 | float => float | rt.Log10($1)
math.floor | float => int | rt.Floor($1)
math.ceil | float => int | rt.Ceil($1)
math.gcd | int, int => int | rt.Gcd($1, $2)

crypto.sha256 | text => text | crypto.Sha256($1)
crypto.sha256 | bytes => text | crypto.Sha256(string($1))
crypto.sha512 | text => text | crypto.Sha512($1)
crypto.sha512 | bytes => text | crypto.Sha512(string($1))
crypto.sha1 | text => text | crypto.Sha1($1)
crypto.sha1 | bytes => text | crypto.Sha1(string($1))
crypto.md5 | text => text | crypto.Md5($1)
crypto.md5 | bytes => text | crypto.Md5(string($1))
crypto.hmac | text, text => text | crypto.Hmac($1, $2)
crypto.hmac | bytes, bytes => text | crypto.Hmac(string($1), string($2))
crypto.file_sha256 | text => text | crypto.FileSha256($1)
crypto.random_bytes | int => bytes | crypto.RandomBytes($1)
crypto.hash_password | text => text | crypto.HashPassword($1)
crypto.check_password | text, text => bool | crypto.CheckPassword($1, $2)
crypto.encrypt | text, text => bytes | crypto.Encrypt($1, $2)
crypto.encrypt | bytes, text => bytes | crypto.Encrypt(string($1), $2)
crypto.decrypt | bytes, text => bytes | crypto.Decrypt($1, $2)
crypto.token | int => text | crypto.Token($1)
crypto.base64 | text => text | crypto.Base64($1)
crypto.base64 | bytes => text | crypto.Base64(string($1))
crypto.from_base64 | text => text | crypto.FromBase64($1)
crypto.hex | text => text | crypto.Hex($1)
crypto.hex | bytes => text | crypto.Hex(string($1))
crypto.from_hex | text => text | crypto.FromHex($1)

system.args | => list<text> | system.Args()
system.env | text => text | system.Env($1)
system.os | => text | system.Os()
system.cores | => int | system.Cores()
system.folder | => text | system.Folder()
system.home | => text | system.Home()
system.run! | text, list<text> => text | system.Run($1, $2)

net.connect | text, int => socket | net.Connect($1, $2)
net.connect_secure | text, int => socket | secure.Connect($1, $2)
net.listen | int => server | net.Listen("127.0.0.1", $1)
net.listen | text, int => server | net.Listen($1, $2)
net.udp | => udp | net.OpenUdp("", 0)
net.udp | int => udp | net.OpenUdp("127.0.0.1", $1)
net.udp | text, int => udp | net.OpenUdp($1, $2)

socket.send! | socket, text => none | $1.Send($2)
socket.send! | socket, bytes => none | $1.Send(string($2))
socket.read! | socket => bytes | $1.Read()
socket.read! | socket, int => bytes | $1.ReadExactly($2)
socket.read_line! | socket => text | $1.ReadLine()
socket.read_all! | socket => bytes | $1.ReadAll()
socket.timeout! | socket, float => none | $1.Timeout($2)
socket.address | socket => text | $1.Address()
socket.close! | socket => none | $1.Close()
server.accept! | server => socket | $1.Accept()
server.serve! | server, fn(socket)->b => none | $1.Serve($2)
server.port | server => int | $1.Port()
server.timeout! | server, float => none | $1.Timeout($2)
server.close! | server => none | $1.Close()
udp.send! | udp, text, int, text => none | $1.Send($2, $3, $4)
udp.send! | udp, text, int, bytes => none | $1.Send($2, $3, string($4))
udp.reply! | udp, text => none | $1.Reply($2)
udp.reply! | udp, bytes => none | $1.Reply(string($2))
udp.read! | udp => bytes | $1.Read()
udp.sender | udp => text | $1.Sender()
udp.sender_port | udp => int | $1.SenderPort()
udp.port | udp => int | $1.Port()
udp.timeout! | udp, float => none | $1.Timeout($2)
udp.close! | udp => none | $1.Close()

net.is_open | text, int => bool | net.IsOpen($1, $2)
net.open_ports | text, int, int => list<int> | net.OpenPorts($1, $2, $3)
net.lookup | text => list<text> | net.Lookup($1)
net.my_ip | => text | net.MyIp()
`

type signature struct {
	name     string
	params   []string
	result   string
	code     string
	effect   bool
	value    bool
	package_ string
}

var builtins = map[string][]*signature{}
var modules = map[string]bool{"go": true} // go.package.Name is Go's own library, see golib.go

func init() {
	for _, line := range strings.Split(builtin_table, "\n") {
		cols := strings.SplitN(line, " | ", 3)
		if len(cols) != 3 {
			continue
		}
		s := &signature{name: cols[0], code: cols[2]}
		if strings.HasSuffix(s.name, "!") {
			s.name, s.effect = strings.TrimSuffix(s.name, "!"), true
		}
		if strings.HasSuffix(s.name, "=") {
			s.name, s.value = strings.TrimSuffix(s.name, "="), true
		}
		both := strings.SplitN(cols[1], "=>", 2)
		s.params, s.result = split_types(both[0]), strings.TrimSpace(both[1])
		for _, p := range []string{"web", "json", "math", "crypto", "system", "net", "secure", "regex", "csv", "zip", "url", "stats", "color"} {
			if strings.HasPrefix(s.code, p+".") || strings.Contains(s.code, "("+p+".") {
				s.package_ = p
			}
		}
		if dot := strings.Index(s.name, "."); dot > 0 {
			if home := s.name[:dot]; home != "task" && home != "request" && home != "answer" && home != "socket" && home != "server" && home != "udp" {
				modules[home] = true // the others only work on a value
			}
		}
		builtins[s.name] = append(builtins[s.name], s)
	}
}

func split_types(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, c := range s {
		switch c {
		case '<', '(':
			depth++
		case '>', ')':
			if c == ')' || s[i-1] != '-' {
				depth--
			}
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if last := strings.TrimSpace(s[start:]); last != "" {
		out = append(out, last)
	}
	return out
}

// read_type turns "list<a>" into a type; letters share one unknown per call.
func read_type(s string, vars map[string]*typ) *typ {
	switch s {
	case "int":
		return int_t
	case "float":
		return float_t
	case "bool":
		return bool_t
	case "text":
		return text_t
	case "bytes":
		return bytes_t
	case "socket":
		return socket_t
	case "server":
		return server_t
	case "udp":
		return udp_t
	case "request":
		return &typ{kind: k_request}
	case "reply":
		return &typ{kind: k_reply}
	case "answer":
		return &typ{kind: k_answer}
	case "data":
		return data_t
	case "none":
		return none_t
	}
	if strings.HasPrefix(s, "fn(") {
		cut := strings.Index(s, ")->")
		t := &typ{kind: k_callback}
		for _, a := range split_types(s[3:cut]) {
			t.args = append(t.args, read_type(a, vars))
		}
		t.args = append(t.args, read_type(s[cut+3:], vars))
		return t
	}
	if i := strings.Index(s, "<"); i > 0 {
		t := &typ{kind: k_list}
		if s[:i] == "map" {
			t.kind = k_map
		}
		if s[:i] == "task" {
			t.kind = k_task
		}
		if s[:i] == "maybe" {
			t.kind = k_maybe
		}
		for _, a := range split_types(s[i+1 : len(s)-1]) {
			t.args = append(t.args, read_type(a, vars))
		}
		return t
	}
	if vars[s] == nil {
		vars[s] = new_var()
	}
	return vars[s]
}

// could_match says whether a value of type have may be given where want is asked.
func could_match(have, want *typ, letter string) bool {
	have, want = real(have), real(want)
	if have.kind == k_none {
		return false
	}
	if want.kind != k_var || letter == "o" {
		have = strip(have)
		if have.kind == k_go && want.kind != k_go { // a time.Duration works as a number
			if have = go_plain(have); have == nil {
				return false
			}
		}
	}
	if want.kind == k_var {
		return allowed(have, letter)
	}
	if have.kind == k_var {
		return true
	}
	if want.kind == k_callback {
		return have.kind == k_fn
	}
	if have.kind != want.kind {
		return have.kind == k_int && want.kind == k_float
	}
	for i := range want.args {
		h, w := real(have.args[i]), real(want.args[i])
		if h.kind != k_var && w.kind != k_var && h.kind != w.kind {
			return false
		}
	}
	return true
}

// allowed checks the promises behind the letters o and k.
func allowed(t *typ, letter string) bool {
	k := real(t).kind
	if p := go_plain(t); p != nil {
		if u := real(t).native.under(); letter == "o" {
			return u.is("int64") || u.is("float64") || u.is("string")
		}
		return p.kind == k_int || p.kind == k_text || letter == "a"
	}
	switch letter {
	case "o":
		return k == k_var || k == k_int || k == k_float || k == k_text || k == k_bytes
	case "k":
		return k == k_var || k == k_int || k == k_float || k == k_text || k == k_bytes || k == k_bool
	}
	return true
}

// may_give_nothing lists the built-ins whose function doesn't have to return a value.
var may_give_nothing = map[string]bool{"together": true, "start": true, "server.serve": true, "web.serve": true}

// method_home is the module whose functions a value can be asked for directly: name.upper()
func method_home(t *typ) string {
	switch real(t).kind {
	case k_text:
		return "text"
	case k_bytes:
		return "bytes"
	case k_socket:
		return "socket"
	case k_server:
		return "server"
	case k_udp:
		return "udp"
	case k_task:
		return "task"
	case k_request:
		return "request"
	case k_answer:
		return "answer"
	}
	return ""
}

// is_handle is true for open connections. Their own functions win over yours of the same
// name, so your fn send(client, x) can call client.send(x).
func is_handle(t *typ) bool {
	k := real(t).kind
	return k == k_socket || k == k_server || k == k_udp || k == k_task || k == k_request || k == k_answer
}
