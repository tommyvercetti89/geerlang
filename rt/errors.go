// Package rt is the engine that every compiled Geer program carries inside it.
package rt

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Lang is the language of error messages: "en" or "tr". `geer build` bakes it in.
var Lang = "en"

// Err is a failure that `or` can catch.
type Err struct {
	Code string
	Args []any
	file string
	line int
}

var messages = map[string][2]string{
	"overflow":      {"this number got too big. Whole numbers stop at about 9 quintillion.\nMake one side a decimal, like 2.0, if you need to go further.", "sayı çok büyüdü. Tam sayılar yaklaşık 9 kentilyonda biter.\nDaha büyüğü gerekiyorsa bir tarafı ondalıklı yaz, 2.0 gibi."},
	"zero-divide":   {"this divides by zero.\nCheck the number first, or add a fallback: (a / b) or 0", "burada sıfıra bölme var.\nÖnce sayıyı kontrol et ya da yedek değer ver: (a / b) or 0"},
	"list-index":    {"this list has %v items, but you asked for number %v.\nCounting starts at 0, so the last one is %v.", "bu listede %v eleman var, sen %v numarayı istedin.\nSaymaya 0'dan başlanır, yani sonuncusu %v."},
	"list-one":      {"this list has 1 item, but you asked for number %v.\nCounting starts at 0, so its only item is number 0.", "bu listede 1 eleman var, sen %v numarayı istedin.\nSaymaya 0'dan başlanır, yani tek elemanın numarası 0."},
	"list-empty":    {"this list is empty, so there is nothing to take out of it.", "bu liste boş, içinden alınacak bir şey yok."},
	"text-index":    {"this text has %v characters, but you asked for number %v.", "bu metinde %v karakter var, sen %v numarayı istedin."},
	"byte-index":    {"there are %v bytes here, but you asked for number %v.", "burada %v bayt var, sen %v numarayı istedin."},
	"byte-range":    {"%v doesn't fit in a byte. A byte holds 0 to 255.", "%v bir bayta sığmaz. Bayt 0 ile 255 arasını tutar."},
	"not-text":      {"these bytes are not readable text.\nLook at them with .dump(), or add a fallback: text(b) or \"\"", "bu baytlar okunabilir metin değil.\n.dump() ile bak ya da yedek değer ver: text(b) or \"\""},
	"pack-size":     {"a number is packed in 1 to 8 bytes, not %v.", "sayı 1 ile 8 bayt arasında paketlenir, %v olmaz."},
	"pack-fit":      {"%v doesn't fit in %v bytes. Only numbers from 0 up can be packed.", "%v, %v bayta sığmıyor. Sadece 0 ve üstü sayılar paketlenir."},
	"bad-base":      {"base %v doesn't exist here. It goes from 2 to 36.", "%v tabanı yok. Taban 2 ile 36 arasında olur."},
	"slice":         {"this has %v items, so %v..%v doesn't fit.", "burada %v eleman var, %v..%v aralığı sığmıyor."},
	"no-key":        {"there is no %v in this map.\nIf that can happen, add a fallback: ages[\"x\"] or 0", "bu sözlükte %v yok.\nOlmama ihtimali varsa yedek değer ver: ages[\"x\"] or 0"},
	"not-number":    {"%v is not a number.\nIf that can happen, add a fallback: number(x) or 0", "%v bir sayı değil.\nBöyle bir ihtimal varsa yedek değer ver: number(x) or 0"},
	"not-found":     {"%v is not in this list, so it can't be removed.", "%v bu listede yok, o yüzden çıkarılamadı."},
	"too-deep":      {"this function keeps calling itself and never stops.\nIt needs an if that returns without another call.", "bu fonksiyon durmadan kendini çağırıyor.\nKendini çağırmadan return yapan bir if gerekiyor."},
	"negative-pow":  {"a whole number can't be raised to a negative power.\nMake it a decimal: 2.0 ** -1", "tam sayının negatif kuvveti alınamaz.\nOndalıklı yaz: 2.0 ** -1"},
	"bad-random":    {"random(%v, %v) has nothing to pick from. The small number goes first.", "random(%v, %v) içinde seçilecek sayı yok. Küçük sayı önce yazılır."},
	"no-input":      {"I was waiting for input, but it ended.", "girdi bekliyordum ama girdi bitti."},
	"none":          {"%v is none here, so there is nothing to use.\nCheck it first with if x != none, or add a fallback: x or 0", "%v burada none, yani içinde kullanılacak bir şey yok.\nÖnce if x != none ile kontrol et ya da yedek değer ver: x or 0"},
	"none-here":     {"this is none, so there is nothing to use.\nCheck it first with if x != none, or add a fallback: x or 0", "bu değer none, yani içinde kullanılacak bir şey yok.\nÖnce if x != none ile kontrol et ya da yedek değer ver: x or 0"},
	"circle":        {"these records lead back to themselves, so this would never end.", "bu kayıtlar dönüp kendine bağlanıyor, bu iş hiç bitmezdi."},
	"fail":          {"%v", "%v"},
	"file-missing":  {"I can't find the file %v.\nI looked in %v.", "%v dosyasını bulamadım.\nBaktığım klasör: %v"},
	"file-denied":   {"I'm not allowed to touch %v.\nIt may be open elsewhere or need other permissions.", "%v için iznim yok.\nBaşka bir programda açık olabilir ya da yetki istiyordur."},
	"file-exists":   {"%v already exists, so I left it alone.", "%v zaten var, o yüzden dokunmadım."},
	"file-other":    {"something went wrong with %v: %v", "%v ile ilgili bir sorun çıktı: %v"},
	"web-reach":     {"I couldn't reach %v.\nCheck the address and your connection.", "%v adresine ulaşamadım.\nAdresi ve bağlantını kontrol et."},
	"web-status":    {"%v answered with %v instead of a page.", "%v sayfa yerine %v cevabını verdi."},
	"json-parse":    {"this isn't valid JSON. It stops making sense around character %v.", "bu geçerli bir JSON değil. %v. karakter civarında bozuluyor."},
	"json-key":      {"this JSON has no %v here.\nIf that can happen, add a fallback with or.", "bu JSON'da burada %v yok.\nOlmama ihtimali varsa or ile yedek değer ver."},
	"json-kind":     {"this JSON value is %v, and that doesn't work here.", "bu JSON değeri %v, burada işe yaramıyor."},
	"net-lookup":    {"I couldn't find an address for %v.", "%v için bir adres bulamadım."},
	"net-refused":   {"%v refused the connection. Nothing is listening on that port.", "%v bağlantıyı reddetti. O portu dinleyen bir şey yok."},
	"net-silent":    {"%v didn't answer in time.\nIt may be off, or a firewall may be in the way.", "%v zamanında cevap vermedi.\nKapalı olabilir ya da araya bir güvenlik duvarı giriyordur."},
	"net-connect":   {"I couldn't connect to %v: %v", "%v adresine bağlanamadım: %v"},
	"net-trust":     {"%v showed a certificate I can't trust: %v", "%v güvenemediğim bir sertifika gösterdi: %v"},
	"net-busy":      {"port %v is already in use.\nStop the other program or pick another port.", "%v portu zaten kullanılıyor.\nDiğer programı kapat ya da başka bir port seç."},
	"net-denied":    {"I'm not allowed to listen on port %v.\nPorts below 1024 often need admin rights. Try 8080.", "%v portunu dinleme iznim yok.\n1024'ün altındaki portlar çoğu zaman yönetici yetkisi ister. 8080 dene."},
	"net-listen":    {"I couldn't listen on port %v: %v", "%v portunu dinleyemedim: %v"},
	"net-closed":    {"the other side closed the connection.", "karşı taraf bağlantıyı kapattı."},
	"net-timeout":   {"nothing arrived in %v seconds.\nTo wait longer, use timeout(60) on it. 0 waits forever.", "%v saniye içinde bir şey gelmedi.\nDaha uzun beklemek için timeout(60) kullan. 0 yazarsan süresiz bekler."},
	"net-done":      {"this connection was already closed.", "bu bağlantı zaten kapatılmıştı."},
	"net-long":      {"this line went past a million characters without ending, so I stopped reading.", "bu satır bir milyon karakteri geçti ve bitmedi, okumayı bıraktım."},
	"net-nobody":    {"there is nobody to reply to yet. Read something first.", "henüz cevap verilecek kimse yok. Önce bir şey oku."},
	"net-other":     {"the connection had a problem: %v", "bağlantıda bir sorun çıktı: %v"},
	"task-limit":    {"at least 1 has to run at a time, not %v.", "aynı anda en az 1 iş çalışmalı, %v olmaz."},
	"bad-status":    {"%v is not a status a server can send. 200 is fine, 404 is not found.", "%v bir sunucu durumu değil. 200 tamam, 404 bulunamadı demektir."},
	"bad-pattern":   {"I can't read the pattern %v: %v", "%v desenini okuyamadım: %v"},
	"bad-hash":      {"this is not a stored password. Make one with crypto.hash_password.", "bu saklanmış bir parola değil. crypto.hash_password ile oluşturulur."},
	"not-encrypted": {"this data was not made by crypto.encrypt.", "bu veri crypto.encrypt ile oluşturulmamış."},
	"bad-password":  {"I couldn't open this. The password is wrong, or the data was changed.", "bunu açamadım. Parola yanlış ya da veri değiştirilmiş."},
	"bad-date":      {"%v is not a date I can read. Write it like 2026-12-23 or 2026-12-23 14:30.", "%v okuyabildiğim bir tarih değil. 2026-12-23 ya da 2026-12-23 14:30 gibi yaz."},
	"bad-port":      {"%v is not a port. Ports go from 1 to 65535.", "%v bir port değil. Portlar 1 ile 65535 arasındadır."},
	"bad-decode":    {"this text is not valid %v.", "bu metin geçerli bir %v değil."},
	"run-failed":    {"%v didn't finish well: %v", "%v düzgün bitmedi: %v"},
	"math-domain":   {"%v has no answer for %v.", "%v işleminin %v için bir sonucu yok."},
	"text-width":    {"lines need room for at least 1 character, not %v.", "satıra en az 1 karakter sığmalı, %v olmaz."},
	"web-slow":      {"%v didn't answer within %v seconds.\nThe last value of web.request is how long to wait. 0 waits forever.", "%v, %v saniye içinde cevap vermedi.\nweb.request'in son değeri bekleme süresidir. 0 yazarsan süresiz bekler."},
	"bad-csv":       {"line %v of this table is broken: %v", "bu tablonun %v. satırı bozuk: %v"},
	"csv-mark":      {"one character stands between the cells of a table, like \",\" or \";\". %v doesn't work.", "tablonun hücreleri arasında tek bir karakter durur, \",\" ya da \";\" gibi. %v olmaz."},
	"csv-twice":     {"two columns of this table are called %v. Read it with csv.parse instead.", "bu tabloda %v adında iki sütun var. Bunun yerine csv.parse ile oku."},
	"csv-wide":      {"row %v has %v cells, but the first row only names %v.\nMaybe the separator is another one, like \";\".", "%v. satırda %v hücre var ama ilk satırda %v isim yazıyor.\nBelki ayraç farklıdır, \";\" gibi."},
	"bad-zip":       {"I can't read %v as an archive. It is damaged or something else.", "%v dosyasını arşiv olarak okuyamadım. Bozuk ya da başka bir şey."},
	"zip-missing":   {"the archive %v has no %v.\nzip.list shows what is inside.", "%v arşivinde %v yok.\nİçindekileri zip.list gösterir."},
	"zip-outside":   {"%v in this archive wants to land outside the folder or is a link. I unpacked nothing.\nSuch archives are often made to do harm.", "bu arşivdeki %v klasörün dışına çıkmak istiyor ya da bir bağlantı. Hiçbir şeyi açmadım.\nBöyle arşivler çoğu zaman zarar vermek için hazırlanır."},
	"zip-big":       {"%v would get far too big when unpacked, so I stopped.", "%v açılınca fazla büyük olurdu, o yüzden durdum."},
	"zip-twice":     {"two files would be called %v in the archive.", "arşivde iki dosyanın adı da %v olurdu."},
	"bad-pack":      {"these bytes were not made by zip.pack, or they are damaged.", "bu baytlar zip.pack ile oluşturulmamış ya da bozulmuş."},
	"bad-url":       {"%v is not a web address I can read.", "%v okuyabildiğim bir web adresi değil."},
	"stats-few":     {"%v needs at least %v numbers, but the list has %v.", "%v en az %v sayı ister, listede %v tane var."},
	"stats-pairs":   {"both lists need the same length. One has %v numbers, the other %v.", "iki listenin boyu aynı olmalı. Birinde %v, diğerinde %v sayı var."},
	"stats-flat":    {"all numbers in one of the lists are the same, so there is no correlation.", "listelerden birindeki bütün sayılar aynı, bu yüzden korelasyon yok."},
	"stats-percent": {"%v is not a percentage. It goes from 0 to 100.", "%v bir yüzde değil. Yüzde 0 ile 100 arasındadır."},
	"go-error":      {"Go says: %v", "Go şunu dedi: %v"},
	"go-panic":      {"Go stopped this call: %v", "Go bu çağrıyı durdurdu: %v"},
	"go-nil":        {"there is nothing behind this Go value, so it can't be used.\nCheck it first with if x != none.", "bu Go değerinin arkasında bir şey yok, o yüzden kullanılamaz.\nÖnce if x != none ile kontrol et."},
	"go-end":        {"there is nothing left to read here.\nTo stop quietly at the end, add a fallback with or.", "burada okunacak bir şey kalmadı.\nSonunda sessizce durmak için or ile yedek değer ver."},
	"go-fit":        {"%v doesn't fit into the %v that Go wants here.", "%v sayısı Go'nun burada istediği %v türüne sığmıyor."},
	"go-rune":       {"this needs exactly one character, not %v.", "burada tam olarak bir karakter gerekiyor, gelen: %v."},
	"go-size":       {"this needs exactly %v items, but there are %v.", "burada tam %v eleman gerekiyor ama %v tane var."},
	"go-any":        {"Go gave back a %v, and Geer has no form for that.", "Go bir %v verdi, Geer'de bunun karşılığı yok."},
	"negative":      {"%v can't be negative here.", "%v burada negatif olamaz."},
}

// Text gives the message in the chosen language.
func (e *Err) Text() string {
	pair, ok := messages[e.Code]
	if !ok {
		return e.Code
	}
	pick := pair[0]
	if Lang == "tr" {
		pick = pair[1]
	}
	return fmt.Sprintf(pick, e.Args...)
}

// Fail stops the program with a friendly message, unless an `or` catches it.
//
//go:noinline
func Fail(code string, args ...any) {
	panic(&Err{Code: code, Args: args})
}

var last_failure string

// UserFail is fail("...") in Geer.
func UserFail(message string) { Fail("fail", message) }

// LastError is error() in Geer: the message of the last failure `or` caught.
func LastError() string { return last_failure }

func caught(r any, depth int) {
	e := as_failure(r)
	if e.Code == "no-input" { // asking again would never end
		panic(r)
	}
	Depth = depth
	eq_depth = 0
	last_failure = strings.SplitN(e.Text(), "\n", 2)[0]
}

// Or runs try, and falls back when it fails.
func Or[T any](try func() T, fallback func() T) T {
	value, ok := attempt(try)
	if ok {
		return value
	}
	return fallback()
}

func attempt[T any](try func() T) (value T, ok bool) {
	depth := Depth
	defer func() {
		if !ok {
			if r := recover(); r != nil {
				caught(r, depth)
			}
		}
	}()
	value = try()
	return value, true
}

// OrDo is Or for things that give nothing back.
func OrDo(try func(), fallback func()) {
	_, ok := attempt(func() bool { try(); return true })
	if !ok {
		fallback()
	}
}

// Depth counts nested recursive calls, so endless recursion ends in a clear message.
var Depth int

const max_depth = 200_000

func Enter() {
	Depth++
	if Depth > max_depth {
		too_deep()
	}
}

//go:noinline
func too_deep() { Fail("too-deep") }

func Leave() { Depth-- }

var out = bufio.NewWriterSize(os.Stdout, 64*1024)
var in = bufio.NewReader(os.Stdin)
var live bool

// editor holds the main file's name while the program runs inside an editor.
var editor string

func Flush() { out.Flush() }

// Exit leaves the program after everything printed so far is shown.
func Exit(code int64) {
	out.Flush()
	os.Exit(int(code))
}

// Run starts a Geer program and turns failures into readable messages.
func Run(body func()) {
	if l := os.Getenv("GEER_LANG"); l == "en" || l == "tr" {
		Lang = l
	}
	if info, err := os.Stdout.Stat(); err == nil {
		live = info.Mode()&os.ModeCharDevice != 0
	}
	if editor = os.Getenv("GEER_EDITOR"); editor != "" {
		live = true // somebody is watching, even though it isn't a terminal
	}
	live = live || Direct
	defer func() {
		r := recover()
		if r == nil {
			out.Flush()
			return
		}
		out.Flush()
		e := as_failure(r)
		e.remember_line()
		message := e.Message()
		complain(message)
		if path := os.Getenv("GEER_LAST"); path != "" {
			os.WriteFile(path, []byte(e.Code+"\n"+message), 0o644)
		}
		os.Exit(1)
	}()
	body()
	finish()
}

// complain shows a failure. An editor reads output and errors through two pipes and can't
// tell which came first, so there both take the same one.
func complain(message string) {
	out.Flush()
	if editor != "" {
		fmt.Fprintln(os.Stdout, message)
		return
	}
	fmt.Fprintln(os.Stderr, message)
}

func find_line() (string, int) {
	spots := make([]uintptr, 256)
	n := runtime.Callers(2, spots)
	frames := runtime.CallersFrames(spots[:n])
	for {
		frame, more := frames.Next()
		if strings.HasSuffix(frame.File, ".geer") {
			return filepath.Base(frame.File), frame.Line
		}
		if !more {
			return ".geer", 0
		}
	}
}

func Print(values ...any) {
	for i, v := range values {
		if i > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(Show(v))
	}
	out.WriteByte('\n')
	if live {
		out.Flush()
	}
}

func Write(values ...any) {
	for _, v := range values {
		out.WriteString(Show(v))
	}
	if live {
		out.Flush()
	}
}

func Input(prompt string) string {
	out.WriteString(prompt)
	out.Flush()
	var line string
	var err error
	if ShareInput {
		Wait(func() { line, err = read_only_a_line() })
	} else {
		Wait(func() { line, err = in.ReadString('\n') })
	}
	if err != nil && (err != io.EOF || line == "") {
		Fail("no-input")
	}
	return strings.TrimRight(line, "\r\n")
}

// read_only_a_line takes nothing beyond the line, so that go.os.Stdin finds the rest.
func read_only_a_line() (string, error) {
	var line []byte
	one := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(one)
		if line = append(line, one[:n]...); err != nil || n == 1 && one[0] == '\n' {
			return string(line), err
		}
	}
}

// FailAs and ExitAs never come back, so they fit wherever a value of any type is needed.
func FailAs[T any](message string) T {
	UserFail(message)
	panic("unreachable")
}

func ExitAs[T any](code int64) T {
	Exit(code)
	panic("unreachable")
}
