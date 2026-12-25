package main

import (
	"fmt"
	"strings"
)

// problem is a mistake found before the program runs.
type problem struct {
	file string // empty for the main file
	line int
	code string
	args []any
}

func fail(line int, code string, args ...any) { panic(&problem{line: line, code: code, args: args}) }

var lang = "en"

func say(en, tr string) string {
	if lang == "tr" {
		return tr
	}
	return en
}

// With GEER_EDITOR set, an editor reads along. It gets places it can turn into links.
var editor bool

// main_file is the name of the file geer was asked to work on.
var main_file = "main.geer"

// place says where something is: "Line 3: ", "helpers.geer, line 3: ", and for
// editors "helpers.geer:3: ". An empty file means the main one.
func place(file string, line int, inside bool) string {
	if editor {
		if file == "" {
			return fmt.Sprintf("%s:%d: ", main_file, line)
		}
		return fmt.Sprintf("%s.geer:%d: ", file, line)
	}
	if file != "" {
		return fmt.Sprintf(say("%s.geer, line %d: ", "%s.geer, satır %d: "), file, line)
	}
	if inside { // in the middle of a list of notes
		return fmt.Sprintf(say("line %d: ", "satır %d: "), line)
	}
	return fmt.Sprintf(say("Line %d: ", "Satır %d: "), line)
}

func (p *problem) text() string {
	pair, ok := messages[p.code]
	if !ok {
		pair = [2]string{"something is off here (" + p.code + ").", "burada bir terslik var (" + p.code + ")."}
	}
	where := place(p.file, p.line, false)
	if !strings.Contains(pair[0], "%") {
		return where + say(pair[0], pair[1])
	}
	args := make([]any, len(p.args))
	for i, a := range p.args {
		if t, ok := a.(*typ); ok {
			a = describe(t, lang)
		}
		args[i] = a
	}
	return where + fmt.Sprintf(say(pair[0], pair[1]), args...)
}

// The tone: a friend who knows the language, looking at your screen.
// Short, about your own code, no praise, no jokes. Turkish is written, not translated.
var messages = map[string][2]string{
	// reading the text of the program
	"curly-quote":       {"this quote mark is a curly one, probably pasted from a document.\nReplace it with a plain \".", "bu tırnak kıvrık olanlardan, muhtemelen bir belgeden yapıştırıldı.\nDüz tırnakla değiştir: \""},
	"never-closed":      {"the %v here never gets closed.\nPut a %v where it should end.", "burada açılan %v hiç kapanmıyor.\nBitmesi gereken yere %v koy."},
	"never-opened":      {"there is a %v here, but nothing was opened before it.", "burada %v var ama öncesinde açılan bir şey yok."},
	"wrong-close":       {"the %[1]v from line %[2]d closes with %[3]v, but there is a %[4]v here.", "%[2]d. satırdaki %[1]v, %[3]v ile kapanır ama burada %[4]v var."},
	"mixed-indent":      {"this line mixes tabs and spaces.\nPick one for the whole file. Four spaces is the usual choice.", "bu satırda sekme ve boşluk karışmış.\nDosyanın tamamında birini kullan. Genelde dört boşluk seçilir."},
	"bad-dedent":        {"this line doesn't line up with any block above it.", "bu satırın girintisi yukarıdaki hiçbir blokla aynı hizada değil."},
	"odd-indent":        {"this line is pushed in, but no block starts above it.\nMove it left, or check that the line above ends with \":\".", "bu satır içeride ama üstünde başlayan bir blok yok.\nSola çek ya da üst satırın \":\" ile bittiğine bak."},
	"bad-number":        {"I can't read %v as a number.", "%v yazısını sayı olarak okuyamadım."},
	"huge-number":       {"%v is too big for a whole number.\nWrite it as a decimal, with .0 at the end.", "%v tam sayı için fazla büyük.\nSonuna .0 ekleyip ondalıklı yaz."},
	"strange-char":      {"I don't know what to do with %v here.", "buradaki %v işaretini tanımıyorum."},
	"text-never-ends":   {"this text starts with %v but never ends.", "bu metin %v ile başlıyor ama bitmiyor."},
	"bad-escape":        {"\\%v has no meaning in a text.\nFor a backslash, write \\\\ or put r in front: r\"C:\\new\"", "metin içinde \\%v diye bir şey yok.\nTers bölü için \\\\ yaz ya da başına r koy: r\"C:\\new\""},
	"empty-hole":        {"the { } in this text is empty.\nPut a value in it, or write {{ }} to show the braces themselves.", "bu metindeki { } boş.\nİçine bir değer yaz. Parantezin kendisini göstermek için {{ }} yaz."},
	"hole-never-closed": {"a { opens in this text and never closes.\nTo show the brace itself, write {{.", "bu metinde açılan { kapanmıyor.\nParantezin kendisini göstermek için {{ yaz."},
	"bad-hole":          {"I can only show one value in %v.\nTo show braces, double them: {{ }}", "%v içinde tek bir değer gösterebilirim.\nParantezin kendisi için ikişer yaz: {{ }}"},
	// grammar
	"ends-early":       {"this line stops too soon. Something is missing at the end.", "bu satır erken bitiyor. Sonunda bir şey eksik."},
	"surprise":         {"I didn't expect %v here.", "burada %v beklemiyordum."},
	"foreign":          {"Geer has no %v. The word here is: %v", "Geer'de %v yok. Buradaki karşılığı: %v"},
	"single-equals":    {"= puts a value into a name. To compare two things, use ==.", "= bir isme değer verir. İki şeyi karşılaştırmak için == kullan."},
	"missing-colon":    {"this %v line needs a \":\" at the end.", "bu %v satırının sonunda \":\" eksik."},
	"empty-block":      {"nothing is inside this %v.\nThe lines below it need to be pushed in by four spaces.", "bu %v bloğunun içi boş.\nAltındaki satırlar dört boşluk içeride olmalı."},
	"no-braces":        {"blocks here start with \":\" and are pushed in. No braces needed.", "burada bloklar \":\" ile başlar ve içeriden yazılır. Süslü parantez gerekmez."},
	"no-semicolon":     {"no need for \";\". Put the next step on its own line.", "\";\" gerekmiyor. Sonraki adımı ayrı satıra yaz."},
	"no-import":        {"nothing to bring in. Modules are always ready: file.read(\"a.txt\")\nYour own files too: helpers.run() finds helpers.geer in the same folder.", "bir şey eklemen gerekmiyor. Modüller hep hazır: file.read(\"a.txt\")\nKendi dosyaların da: helpers.run() aynı klasördeki helpers.geer dosyasını bulur."},
	"no-var":           {"you can drop %v. Just write: name = value", "%v yazmana gerek yok. Doğrudan yaz: isim = değer"},
	"no-class":         {"Geer has no classes, so %v doesn't work.\nGroup values like this: user = {name: \"Ada\", age: 21}", "Geer'de sınıf yok, o yüzden %v çalışmaz.\nDeğerleri böyle toplarsın: user = {name: \"Ada\", age: 21}"},
	"no-pass":          {"Geer has no pass. Put a real line here, even just print(\"todo\").", "Geer'de pass yok. Buraya gerçek bir satır yaz, print(\"todo\") bile olur."},
	"no-try":           {"Geer has no %v. Catch a failure with or:\ntext = file.read(\"a.txt\") or \"\"", "Geer'de %v yok. Hatayı or ile yakalarsın:\ntext = file.read(\"a.txt\") or \"\""},
	"no-global":        {"a function can read outer names but not change them.\nReturn the new value instead.", "fonksiyon dışarıdaki isimleri okur ama değiştiremez.\nYeni değeri return ile geri ver."},
	"no-del":           {"use remove: ages.remove(\"Ada\") or names.remove_at(0)", "remove kullan: ages.remove(\"Ada\") ya da names.remove_at(0)"},
	"none-use":         {"none is the absence of a value, so there is nothing to work with here.", "none, değer yok demektir. Burada onunla yapılacak bir şey yok."},
	"no-range":         {"ranges are written with two dots: for i in 1..10:\nBoth ends count.", "aralıklar iki noktayla yazılır: for i in 1..10:\nİki uç da dahildir."},
	"print-parens":     {"print needs parentheses: print(\"hi\")", "print parantez ister: print(\"selam\")"},
	"fn-twice":         {"there is already a function called %v on line %d.", "%v adında bir fonksiyon zaten var, %d. satırda."},
	"fn-name-taken":    {"%v is a function, so it can't hold a value too. Pick another name.", "%v bir fonksiyonun adı, ayrıca değer tutamaz. Başka bir isim seç."},
	"default-literal":  {"the default of %v has to be a plain value, like 10, \"a\", none or [].", "%v için varsayılan düz bir değer olmalı: 10, \"a\", none ya da [] gibi."},
	"default-order":    {"%v has no default, but a name before it does.\nPut the names with a default at the end.", "%v için varsayılan yok ama öncesindeki isimde var.\nVarsayılanı olan isimleri sona koy."},
	"lambda-line":      {"a nameless fn fits on one line, like fn(x): x * 2.\nFor more steps, give it a name on its own lines.", "isimsiz fn tek satıra sığar, fn(x): x * 2 gibi.\nDaha fazla adım için ayrı satırlarda isim ver."},
	"pattern-braces":   {"in this text {%v} just means the value %[1]v, so the pattern would be wrong.\nPut r in front of the quote: r\"[0-9]{%[1]v}\"", "bu metinde {%v} sadece %[1]v değeri demek, desen yanlış olurdu.\nTırnağın önüne r koy: r\"[0-9]{%[1]v}\""},
	"param-twice":      {"%v appears twice here. Each name needs to be different.", "%v burada iki kez geçiyor. İsimler farklı olmalı."},
	"field-twice":      {"this record has %v twice.", "bu kayıtta %v iki kez var."},
	"nested-fn":        {"functions live at the left edge of the file, not inside other blocks.", "fonksiyonlar dosyanın en solunda durur, başka blokların içinde değil."},
	"lonely-else":      {"this else has no if right above it.\nCheck that the two start at the same column.", "bu else'in hemen üstünde bir if yok.\nİkisinin aynı hizada başladığına bak."},
	"loop-only":        {"%v only works inside a for.", "%v sadece for içinde çalışır."},
	"return-outside":   {"return only works inside a fn. To stop the program, use exit().", "return sadece fn içinde çalışır. Programı bitirmek için exit() kullan."},
	"chain-assign":     {"give one name a value per line.", "her satırda tek bir isme değer ver."},
	"many-assign":      {"one name per line, please: a = 1, then b = 2 below it.", "her satıra bir isim: önce a = 1, altına b = 2."},
	"cant-assign":      {"the left side of = has to be a name, like total = 5.", "= işaretinin solunda bir isim olmalı, total = 5 gibi."},
	"too-nested":       {"this line has too many layers inside each other. Split it up.", "bu satırda iç içe çok fazla katman var. Parçalara böl."},
	"named-arg":        {"values go in by order, not by name: greet(\"Ada\", 3)", "değerler isimle değil sırayla verilir: greet(\"Ada\", 3)"},
	"range-spare":      {"%v is already a range, so the word range is too much.\nWrite just %v. Both ends count.", "%v zaten bir aralık, range kelimesi fazla.\nSadece %v yaz. İki uç da dahildir."},
	"range-python":     {"range(%v) is written %v here.\nBoth ends count, so the last number is one lower than in Python.", "range(%v) burada %v diye yazılır.\nİki uç da dahil olduğu için son sayı Python'dakinden bir eksik."},
	"colon-slice":      {"parts of a list use two dots: names[0..2]\nBoth ends count.", "listenin bir parçası iki noktayla alınır: names[0..2]\nİki uç da dahildir."},
	"two-texts":        {"two texts sit side by side. Join them with +.", "iki metin yan yana duruyor. + ile birleştir."},
	"inline-if":        {"if can't sit inside a line. Give it its own lines.", "if satırın ortasında kullanılmaz. Kendi satırına al."},
	"no-tuple":         {"for a group of values use a list: [1, 2]", "birden fazla değer için liste kullan: [1, 2]"},
	"no-comprehension": {"build the list with a normal for and append.", "listeyi normal bir for ve append ile doldur."},
	"mixed-braces":     {"this record mixes plain names and other keys.\nUse {name: 1} for records and {\"name\": 1} for maps.", "bu kayıtta düz isimlerle başka anahtarlar karışmış.\nKayıt için {name: 1}, sözlük için {\"name\": 1} yaz."},
	"needs-parens":     {"%v is a function. Call it with parentheses: %[1]v()", "%v bir fonksiyon. Parantezle çağır: %[1]v()"},
	"no-parens":        {"%v is a plain value. Drop the parentheses.", "%v düz bir değer. Parantezleri kaldır."},
	"chain-in":         {"use in on its own. Join several checks with and.", "in tek başına kullanılır. Birden fazla kontrolü and ile bağla."},
	"lonely-equals":    {"== only compares, so this line does nothing. For giving a value, use =.", "== sadece karşılaştırır, bu satır bir şey yapmıyor. Değer vermek için = kullan."},
	"does-nothing":     {"this line works something out and then drops it.\nShow it with print(...) or keep it in a name.", "bu satır bir şey hesaplayıp çöpe atıyor.\nprint(...) ile göster ya da bir isimde sakla."},
	"unused-result":    {"%v gives back a new value and changes nothing itself.\nKeep it: %v", "%v yeni bir değer verir, eldekini değiştirmez.\nSakla: %v"},
	// names
	"unknown":           {"I can't find %q. It has no value yet.", "%q diye bir şey bulamadım. Henüz bir değeri yok."},
	"unknown-near":      {"I can't find %q.\nYou have %q on line %d. Is that the one?", "%q diye bir şey bulamadım.\n%[3]d. satırda %[2]q var, onu mu demek istedin?"},
	"unknown-builtin":   {"I can't find %q.\nDid you mean %v?", "%q diye bir şey bulamadım.\nŞunu mu demek istedin: %v"},
	"in-module":         {"I can't find %q on its own. Its full name is %v.", "%q tek başına yok. Tam adı %v."},
	"unknown-in-module": {"%v has no %q.\nIt has: %v", "%v içinde %q yok.\nOlanlar: %v"},
	"used-before":       {"%q is used here before it gets a value.", "%q burada kullanılıyor ama henüz değer almamış."},
	"maybe-unset":       {"%q may have no value here. It only gets one inside a block, on line %d.\nGive it a starting value above that block.", "%q burada değersiz kalabilir. Sadece %d. satırdaki bloğun içinde değer alıyor.\nBloktan önce bir başlangıç değeri ver."},
	"loop-ended":        {"%q only lives inside the loop on line %d.\nTo keep it, store it in a name that has a value before the loop.", "%q sadece %d. satırdaki döngünün içinde yaşar.\nSaklamak için döngüden önce değer verdiğin bir isme koy."},
	"no-file":           {"I can't find %q.\nIf it is another file of yours, %[1]v.geer has to be in the same folder.", "%q diye bir şey bulamadım.\nKendi dosyalarından biriyse %[1]v.geer aynı klasörde olmalı."},
	"file-assign":       {"%v belongs to %v.geer. It can be read here but not changed.\nAdd a function there that returns the new value.", "%v, %v.geer dosyasına ait. Buradan okunur ama değiştirilemez.\nO dosyaya yeni değeri döndüren bir fonksiyon ekle."},
	"early-use":         {"%v uses %q, and that has no value yet at this point.\nMove the call below the line that sets it.", "%v fonksiyonu %q kullanıyor ama onun burada henüz değeri yok.\nÇağrıyı, değeri veren satırın altına taşı."},
	"global-change":     {"%q lives outside this function. A function can read it but not change it.\nReturn the new value and store it outside.", "%q bu fonksiyonun dışında duruyor. Fonksiyon onu okur ama değiştiremez.\nYeni değeri return ile ver, dışarıda sakla."},
	"builtin-value":     {"%v is a function and needs parentheses here.\nTo hand it to another function, wrap it in your own fn.", "%v bir fonksiyon, burada parantez ister.\nBaşka fonksiyona vermek için kendi fn'inin içine al."},
	"module-value":      {"%v is a module. Add what you need from it, like file.read(\"a.txt\").", "%v bir modül. Ne istediğini de yaz, file.read(\"a.txt\") gibi."},
	"not-a-function":    {"%v is %v, not a function, so it can't be called.", "%v bir fonksiyon değil (%v), çağrılamaz."},
	// types
	"type-change":     {"%v was %v on line %d, and now it would become %v.\nUse a new name for the new value.", "%v, %[3]d. satırda %[2]v idi, şimdi %[4]v olacak.\nYeni değer için yeni bir isim kullan."},
	"gives-nothing":   {"this gives no value back, so there is nothing to use or keep.", "bu bir değer döndürmüyor, kullanacak ya da saklayacak bir şey yok."},
	"arg-range":       {"%v takes %d to %d values, but it got %d.", "%v en az %d, en çok %d değer alır ama %d verilmiş."},
	"lambda-count":    {"%v hands %d values to this fn, but it takes %d.", "%v bu fn'e %d değer veriyor ama fn %d alıyor."},
	"lambda-place":    {"a nameless fn only works inside a built-in, like names.sort(fn(n): len(n)).\nHere, write it as fn name(...): on its own lines.", "isimsiz fn sadece hazır fonksiyonların içinde çalışır: names.sort(fn(n): len(n))\nBurada ayrı satırlarda fn isim(...): diye yaz."},
	"arg-count":       {"%v takes %d, but it got %d: %v", "%v %d değer alır ama %d verilmiş: %v"},
	"builtin-count":   {"%v got the wrong number of values.\nIt works like this: %v", "%v fonksiyonuna verilen değer sayısı tutmuyor.\nKullanımı: %v"},
	"builtin-wrong":   {"%v can't work with %v.", "%v bununla çalışmaz: %v"},
	"bad-arg":         {"%v needs %v here, but it got %v.", "%v burada şunu bekliyor: %v. Gelen: %v"},
	"wants-text":      {"%v needs text here, but it got %v.\nTurn it into text first: text(x)", "%v burada metin bekliyor, gelen: %v.\nÖnce metne çevir: text(x)"},
	"wants-whole":     {"%v needs a whole number here, but this can have decimals.\nUse int(x) or round(x).", "%v burada tam sayı bekliyor ama bu ondalıklı olabilir.\nint(x) ya da round(x) kullan."},
	"wants-function":  {"%v needs the name of one of your functions here, but it got %v.", "%v burada senin yazdığın bir fonksiyonun adını bekliyor, gelen: %v."},
	"callback-result": {"%v is given to %v, which needs %v back from it. It returns %v.", "%v, %v içinde kullanılıyor ve ondan beklenen şu: %v. Döndürdüğü: %v"},
	"not-bool":        {"this needs a yes or no question, but it is %v.\nCompare it with something, like x > 0 or len(x) > 0.", "burada evet/hayır sorusu olmalı ama gelen: %v.\nBir şeyle karşılaştır, x > 0 ya da len(x) > 0 gibi."},
	"text-plus":       {"+ can't join %v and %v.\nPut the value inside the text: \"total: {x}\"", "+ şu ikisini birleştiremez: %v, %v.\nDeğeri metnin içine yaz: \"toplam: {x}\""},
	"bytes-plus":      {"+ joins bytes with bytes. These are %v and %v.\nTurn text into bytes first: bytes(\"abc\")", "+ baytları baytlarla birleştirir. Buradakiler: %v, %v.\nÖnce metni bayta çevir: bytes(\"abc\")"},
	"bits-on":         {"%v works on whole numbers, but one side is %v.", "%v tam sayılarla çalışır ama bir taraf şu: %v."},
	"bytes-fixed":     {"bytes can't be changed in place.\nChange a list and turn it back: xs = b.list(), then bytes(xs)", "baytlar yerinde değiştirilemez.\nListede değiştirip geri çevir: xs = b.list(), sonra bytes(xs)"},
	"list-plus":       {"+ joins two lists of the same kind. These are %v and %v.\nTo add one item, use append.", "+ aynı türden iki listeyi birleştirir. Buradakiler: %v, %v.\nTek eleman eklemek için append kullan."},
	"math-on":         {"%v needs numbers, but one side is %v.", "%v sayılarla çalışır ama bir taraf şu: %v."},
	"math-data":       {"this value comes from JSON, so I don't know if it is a number.\nSay it first: int(x), number(x) or text(x)", "bu değer JSON'dan geliyor, sayı mı bilmiyorum.\nÖnce belirt: int(x), number(x) ya da text(x)"},
	"never-equal":     {"these two can never be equal: one is %v, the other is %v.", "bu ikisi asla eşit olmaz: biri %v, diğeri %v."},
	"cant-compare":    {"I can't put %v and %v in order.", "şu ikisi sıralanamaz: %v, %v."},
	"no-order":        {"I can't tell which one is bigger: %v\nNumbers and texts can be ordered. For records, give sort a function.", "hangisinin büyük olduğunu bilemem: %v\nSayılar ve metinler sıralanır. Kayıtlar için sort'a bir fonksiyon ver."},
	"in-wrong":        {"in looks inside lists, maps and texts. This is %v.", "in; liste, sözlük ve metnin içine bakar. Buradaki: %v."},
	"never-in":        {"this can never be found: it holds %v, and you are looking for %v.", "bu asla bulunmaz: içinde %v var, aranan ise %v."},
	"or-nothing":      {"this always has a value (%v), so or has nothing to catch.\nor steps in only when something fails, like number(x) or 0.", "bunun hep bir değeri var (%v), or'un yakalayacağı bir hata yok.\nor sadece bir şey başarısız olunca devreye girer: number(x) or 0"},
	"or-mix":          {"both sides of or need the same kind. The left gives %v, the right %v.", "or'un iki tarafı aynı türden olmalı. Solda %v, sağda %v var."},
	"list-mix":        {"every item in this list has to be %v. This one is %v.", "bu listenin elemanları şu türden: %v. Buna uymuyor: %v."},
	"map-mix":         {"every value in this map has to be %v. This one is %v.", "bu sözlüğün değerleri şu türden: %v. Buna uymuyor: %v."},
	"key-mix":         {"every key in this map has to be %v. This one is %v.", "bu sözlüğün anahtarları şu türden: %v. Buradaki ise: %v."},
	"key-kind":        {"%v can't be a key. Use text or numbers.", "%v anahtar olamaz. Metin ya da sayı kullan."},
	"range-kind":      {"both ends of .. need whole numbers. This one is %v.", ".. işaretinin iki ucu da tam sayı olmalı. Buradaki: %v."},
	"index-kind":      {"items are picked by whole number, like names[0]. This is %v.", "elemanlar tam sayıyla seçilir, names[0] gibi. Buradaki: %v."},
	"index-on":        {"[ ] picks from a list, map or text. This is %v.", "[ ] ile liste, sözlük ya da metinden seçilir. Buradaki: %v."},
	"text-fixed":      {"a text can't be changed letter by letter.\nBuild a new one: name = name.replace(\"a\", \"b\")", "metnin tek harfi değiştirilemez.\nYenisini oluştur: name = name.replace(\"a\", \"b\")"},
	"record-index":    {"records use a dot: user.name", "kayıtlarda nokta kullanılır: user.name"},
	"map-dot":         {"this is a map, and maps use brackets: [\"%v\"]", "bu bir sözlük, köşeli parantez ister: [\"%v\"]"},
	"field-near":      {"this record has no %q. Did you mean %q?", "bu kayıtta %q yok. Şunu mu demek istedin: %q"},
	"field-missing":   {"this record has no %q. It has: %v", "bu kayıtta %q yok. Olanlar: %v"},
	"field-mix":       {"%v holds %v, so %v doesn't fit in.", "%v şu türden: %v. Buna uymuyor: %v."},
	"field-on":        {"this is %v, and it has no %q.", "buradaki %v, içinde %q yok."},
	"return-bare":     {"%v can give back none, so say it here too: return none", "%v none döndürebiliyor, burada da açıkça yaz: return none"},
	"return-mix":      {"%v returned %v before, and here it returns %v.\nA function always gives back the same kind of thing.", "%v önce şunu döndürdü: %v. Burada ise: %v.\nBir fonksiyon hep aynı türden değer döndürür."},
	"missing-return":  {"%v returns a value on some paths but can also reach its end without one.\nAdd a return at the bottom.", "%v bazı yollarda değer döndürüyor ama return'e uğramadan da bitebiliyor.\nEn alta bir return ekle."},
	"unknown-yet":     {"I can't tell yet what is inside this.\nPut the first item in before using it.", "bunun içinde ne olduğunu henüz bilemiyorum.\nKullanmadan önce ilk elemanı ekle."},
	"loop-number":     {"for can't walk over a single number. Use a range: 1..n", "for tek bir sayının üzerinde gezemez. Aralık yaz: 1..n"},
	"not-loopable":    {"for can walk over lists, maps, texts and ranges. This is %v.", "for; liste, sözlük, metin ve aralıkların üzerinde gezer. Buradaki: %v."},
	// Go's own library
	"go-package-value":  {"%v is a package. Add what you need from it, like %v.", "%v bir paket. İçinden ne istediğini de yaz, %v gibi."},
	"go-no-package":     {"after go. comes a package, then the name: go.strings.Repeat(\"ab\", 3)\nWrite it as Go code does, with go. in front.", "go. işaretinden sonra paket, sonra isim gelir: go.strings.Repeat(\"ab\", 3)\nGo kodunda nasılsa öyle yaz, başına go. koy."},
	"go-package":        {"Go's library has no package %v.\nTo see them all: geer lib", "Go'nun kütüphanesinde %v diye bir paket yok.\nHepsini görmek için: geer lib"},
	"go-package-near":   {"Go's library has no package %v.\nDid you mean %v?", "Go'nun kütüphanesinde %v diye bir paket yok.\nŞunu mu demek istedin: %v"},
	"go-which":          {"Go has more than one %v.\nSay which one you mean: %v", "Go'da birden fazla %v var.\nHangisi olduğunu yaz: %v"},
	"go-name":           {"%v has no %q.\nTo see what it has: geer lib %v", "%v içinde %q yok.\nOlanları görmek için: geer lib %v"},
	"go-name-near":      {"%v has no %q.\nDid you mean %v?", "%v içinde %q yok.\nŞunu mu demek istedin: %v"},
	"go-name-set":       {"%v belongs to Go. A program can read it but not change it.", "%v Go'ya ait. Program onu okur ama değiştiremez."},
	"go-method-set":     {"%v is a function, so it can't hold a value.", "%v bir fonksiyon, değer tutamaz."},
	"go-value-set":      {"%v is a plain value, and only a copy of %v would change.\nMake a new one with the right fields instead.", "%v düz bir değer, %v değişse bile sadece kopyası değişirdi.\nBunun yerine doğru alanlarla yenisini oluştur."},
	"go-copy":           {"this list or map comes out of a Go value as a copy, so changing it would do nothing.\nBuild the new one in a name of its own, then store it: x.Args = args", "bu liste ya da sözlük Go değerinden kopya olarak geliyor, değiştirmek bir işe yaramazdı.\nYenisini ayrı bir isimde hazırla, sonra ata: x.Args = args"},
	"go-function":       {"%v doesn't fit into %v, which needs %v.", "%v, %v içine uymuyor. Orada şu gerekiyor: %v"},
	"go-make-record":    {"%v takes its starting values as a record: {Name: value}", "%v başlangıç değerlerini kayıt olarak alır: {Name: değer}"},
	"go-no-fields":      {"%v has no fields to set. Write it with empty parentheses.", "%v türünün ayarlanacak alanı yok. Parantezin içini boş bırak."},
	"go-no-equal":       {"Go can't compare two of these with ==: %v", "Go bunlardan ikisini == ile karşılaştıramaz: %v"},
	"go-keep-first":     {"%v changes the value it belongs to, so that value needs a name.\nPut it in one first: x = ...", "%v ait olduğu değeri değiştirir, o yüzden değerin bir ismi olmalı.\nÖnce bir isme koy: x = ..."},
	"go-no-type":        {"%v uses something of Go that has no form in Geer, like a channel or a pointer to a number.\nTo see what does work, use geer lib.", "%v, Go'nun Geer'de karşılığı olmayan bir şeyini kullanıyor: kanal ya da sayıya işaretçi gibi.\nÇalışanları geer lib ile görebilirsin."},
	"go-no-make":        {"%v only describes what other types can do, so there is nothing to make.", "%v sadece başka türlerin neler yapabildiğini anlatır, kendisi oluşturulamaz."},
	"go-no-bytes":       {"%v writes into bytes it is given, and bytes never change in Geer.\nLook for one that gives its answer back: geer lib shows them.", "%v kendisine verilen baytların içine yazar, Geer'de ise baytlar değişmez.\nCevabını geri veren bir benzeri vardır, geer lib gösterir."},
	"go-no-pointer":     {"%v puts its answer into a Go pointer, and Geer has none.\nFor JSON use json.parse. Otherwise read the text piece by piece.", "%v cevabını Go işaretçisinin içine koyar, Geer'de işaretçi yok.\nJSON için json.parse kullan. Diğerlerinde metni parça parça oku."},
	"go-no-sort":        {"%v would sort a copy, and nothing would change.\nGeer's own sort does it: people = people.sort(fn(p): p.age)", "%v kopyayı sıralardı, hiçbir şey değişmezdi.\nGeer'in kendi sort'u bunu yapar: people = people.sort(fn(p): p.age)"},
	"go-no-exit":        {"%v would leave the program hanging. Use exit() or return.", "%v programı askıda bırakırdı. exit() ya da return kullan."},
	"too-many-versions": {"%v keeps calling itself with new kinds of values, so I can't finish it.", "%v kendini sürekli yeni türden değerlerle çağırıyor, sonunu getiremiyorum."},
}

// stories are what `geer explain` tells: more room, and an example to copy.
var stories = map[string][2]string{
	"missing-colon": {`A ":" tells Geer that a block starts below. Every fn, if, else and for line ends with one.

    if age > 18:
        print("welcome")`, `":" işareti Geer'e altta bir blok başladığını söyler. fn, if, else ve for satırlarının hepsi onunla biter.

    if age > 18:
        print("hoş geldin")`},
	"single-equals": {`One = stores, two == compare.

    age = 18            age now holds 18
    if age == 18:       is it 18?`, `Tek = saklar, çift == karşılaştırır.

    age = 18            age artık 18 tutuyor
    if age == 18:       18'e eşit mi?`},
	"type-change": {`A name keeps one kind of value for its whole life. That is how Geer finds mistakes before the program runs, and also why it runs fast.

    answer = input("Age: ")     text
    age = int(answer)           whole number, new name`, `Bir isim baştan sona aynı türden değer tutar. Geer hataları program çalışmadan böyle bulur, hızı da buradan gelir.

    answer = input("Yaş: ")     metin
    age = int(answer)           tam sayı, yeni isim`},
	"text-plus": {`+ adds numbers or joins texts, but it won't guess when it gets one of each. Put values inside a text with { }.

    age = 21
    print("I am {age} years old")
    print("Next year: {age + 1}")`, `+ sayıları toplar ya da metinleri birleştirir. Biri sayı biri metinse tahmin yürütmez. Değeri { } ile metnin içine yaz.

    age = 21
    print("{age} yaşındayım")
    print("Seneye: {age + 1}")`},
	"or-nothing": {`or has two jobs. Between true/false values it means "either one". After something that can fail, it gives the fallback.

    age = number(input("Age: ")) or 0      not a number? use 0
    notes = file.read("notes.txt") or ""   no file? use ""

A plain name can't fail, so there is nothing to catch. To replace an empty text, use an if.

    if name == "":
        name = "guest"`, `or'un iki işi var. true/false değerler arasında "biri yeterli" demek. Başarısız olabilecek bir işten sonra ise yedek değer verir.

    age = number(input("Yaş: ")) or 0      sayı değilse 0
    notes = file.read("notes.txt") or ""   dosya yoksa ""

Düz bir isim başarısız olamaz, yakalanacak bir şey yoktur. Boş metni değiştirmek için if kullan.

    if name == "":
        name = "misafir"`},
	"maybe-unset": {`The name gets its value inside an if or a loop. When that block doesn't run, the name would be empty, so Geer stops you here.

    grade = "fail"
    if score >= 50:
        grade = "pass"
    print(grade)`, `İsim değerini bir if ya da döngünün içinde alıyor. O blok çalışmazsa isim boş kalırdı, Geer bu yüzden durduruyor.

    grade = "kaldı"
    if score >= 50:
        grade = "geçti"
    print(grade)`},
	"global-change": {`Functions take values in and give values back. They can read names from outside, but changing them from inside makes bugs that are hard to follow.

    fn add_point(score):
        return score + 1

    score = 0
    score = add_point(score)

Lists, maps and records are shared, so a function can still append to a list it receives.`, `Fonksiyon değer alır, değer verir. Dışarıdaki isimleri okuyabilir ama içeriden değiştirmek takibi zor hatalar doğurur.

    fn add_point(score):
        return score + 1

    score = 0
    score = add_point(score)

Liste, sözlük ve kayıtlar paylaşılır. Yani fonksiyon, aldığı listeye append yapabilir.`},
	"missing-return": {`If a function returns a value anywhere, it has to return one on every path.

    fn sign(n):
        if n < 0:
            return "minus"
        return "plus"`, `Bir fonksiyon bir yerde değer döndürüyorsa her yolda döndürmeli.

    fn sign(n):
        if n < 0:
            return "eksi"
        return "artı"`},
	"not-bool": {`if and for need something that is true or false. Geer doesn't guess what an empty list or a zero should mean.

    if len(names) > 0:
    if count != 0:
    if name != "":`, `if ve for, true ya da false olan bir şey ister. Geer boş liste ya da sıfırın ne anlama geldiğini tahmin etmez.

    if len(names) > 0:
    if count != 0:
    if name != "":`},
	"unused-result": {`sort, reverse, upper and friends leave the original alone and hand you a new value. If you don't keep it, it is gone.

    names = names.sort()

append, insert, pop and remove do change the list itself.`, `sort, reverse, upper gibi fonksiyonlar eldekine dokunmaz, yeni bir değer verir. Saklamazsan kaybolur.

    names = names.sort()

append, insert, pop ve remove ise listenin kendisini değiştirir.`},
	"list-index": {`Counting starts at 0. A list with 3 items has numbers 0, 1 and 2, and -1 is the last one.

    names = ["Ada", "Alan", "Grace"]
    print(names[0])       Ada
    print(names[-1])      Grace

To visit everything, let for do the counting.

    for name in names:
        print(name)`, `Saymaya 0'dan başlanır. 3 elemanlı listenin numaraları 0, 1 ve 2'dir. -1 sonuncusudur.

    names = ["Ada", "Alan", "Grace"]
    print(names[0])       Ada
    print(names[-1])      Grace

Hepsini gezmek için sayma işini for'a bırak.

    for name in names:
        print(name)`},
	"too-deep": {`A function that calls itself needs a way out: a case it answers without another call.

    fn fact(n):
        if n < 2:
            return 1
        return n * fact(n - 1)

Also check that every call gets closer to that case.`, `Kendini çağıran fonksiyonun bir çıkışı olmalı: yeni çağrı yapmadan cevap verdiği bir durum.

    fn fact(n):
        if n < 2:
            return 1
        return n * fact(n - 1)

Her çağrının o duruma yaklaştığına da bak.`},
	"not-number": {`The text could not be read as a number. People type all kinds of things, so give a fallback with or, or ask again.

    for:
        age = int(input("Age: ")) or -1
        if age >= 0:
            break
        print("Digits only, please")`, `Metin sayı olarak okunamadı. İnsanlar her şeyi yazabilir, or ile yedek değer ver ya da tekrar sor.

    for:
        age = int(input("Yaş: ")) or -1
        if age >= 0:
            break
        print("Sadece rakam yaz")`},
	"no-key": {`Asking a map for a key it doesn't have is a failure. Check with in, or give a fallback with or.

    counts = {"a": 1}
    counts["b"] = (counts["b"] or 0) + 1`, `Sözlükten olmayan bir anahtarı istemek hatadır. in ile kontrol et ya da or ile yedek değer ver.

    counts = {"a": 1}
    counts["b"] = (counts["b"] or 0) + 1`},
	"overflow": {`Whole numbers go up to 9223372036854775807. Many languages wrap around to a wrong negative number here. Geer stops instead.

    print(2.0 ** 100)      decimals go much further, but lose exact digits`, `Tam sayılar 9223372036854775807'ye kadar gider. Birçok dil burada sessizce yanlış bir eksi sayıya döner. Geer durur.

    print(2.0 ** 100)      ondalıklılar çok daha ileri gider ama son basamaklar kesin olmaz`},
	"zero-divide": {`Nothing can be divided by zero, and % and // follow the same rule.

    average = (total / count) or 0`, `Hiçbir sayı sıfıra bölünmez. % ve // için de aynısı geçerli.

    average = (total / count) or 0`},
	"math-data": {`JSON can hold anything, so Geer doesn't know the kind until the program runs. Say what you expect.

    user = json.parse(answer)
    next_age = int(user.age) + 1
    name = text(user.name)`, `JSON'un içinde her şey olabilir, Geer türünü ancak çalışırken öğrenir. Ne beklediğini söyle.

    user = json.parse(answer)
    next_age = int(user.age) + 1
    name = text(user.name)`},
	"none": {`none means "nothing here yet". A name, a list item or a field of a record may hold it, and you decide what happens then.

    if node.next != none:
        print(node.next.value)

    nickname = user.nickname or "friend"`, `none "burada henüz bir şey yok" demek. Bir isim, liste elemanı ya da kayıt alanı none olabilir, o durumda ne olacağına sen karar verirsin.

    if node.next != none:
        print(node.next.value)

    nickname = user.nickname or "dostum"`},
	"net-refused": {`The computer answered, but no program is waiting on that port. Check the port number, and start the server before the client.

    server = net.listen(8080)               only this computer can connect
    server = net.listen("0.0.0.0", 8080)    the whole network can connect`, `Bilgisayar cevap verdi ama o portu bekleyen bir program yok. Port numarasına bak ve sunucuyu istemciden önce başlat.

    server = net.listen(8080)               sadece bu bilgisayar bağlanabilir
    server = net.listen("0.0.0.0", 8080)    bütün ağ bağlanabilir`},
	"file-missing": {`The file isn't where the program looked. A plain name like "a.txt" means the folder you started the program from, not the folder of the .geer file.

    if file.exists("a.txt"):
        print(file.read("a.txt"))`, `Dosya, programın baktığı yerde değil. "a.txt" gibi düz bir isim, programı başlattığın klasör demektir, .geer dosyasının klasörü değil.

    if file.exists("a.txt"):
        print(file.read("a.txt"))`},
}

func story(code string) string {
	switch code {
	case "list-one":
		code = "list-index"
	case "none-here", "none-use":
		code = "none"
	}
	if s, ok := stories[code]; ok {
		return say(s[0], s[1])
	}
	return ""
}

func indent(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }
