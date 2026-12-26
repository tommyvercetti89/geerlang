# Geer Rehberi

Python biliyorsan yarım saatte öğrenirsin. Örnekleri bir `.geer` dosyasına yazıp `geer run dosya.geer` ile dene.

Windows'ta `geer-0.4.1-setup.exe` ile kurulur. Yönetici izni, internet ya da Go gerekmez. Bir şey çalışmıyorsa `geer doctor` nedenini söyler.

Sıfırdan başlıyorsan önce [Geer'i öğren](docs/ogren.md) derslerine bak. Burası hızlı başvuru içindir.

## Değerler ve isimler

```geer
name = "Ada"
age = 21
height = 1.68
student = true

print("{name} {age} yaşında, seneye {age + 1}")
age += 1
```

- Metnin içine değer koymak için `{ }` yeter. Parantezin kendisi için `{{ }}` yaz.
- Bir isim baştan sona aynı türden değer tutar. `age = "yirmi"` hata verir.
- Tam sayı tutan bir isme ondalıklı değer verirsen Geer onu baştan ondalıklı sayar.
- `7 / 2` sonucu `3.5`, `7 // 2` sonucu `3` olur. `**` üs alır, `%` kalanı verir.
- Sayı taşarsa sessizce bozulmaz, program durur ve yerini söyler.

## Kararlar

```geer
score = 72

if score >= 85:
    print("harika")
else if score >= 50:
    print("geçti")
else:
    print("kaldı")

if 0 < score < 100 and score != 50:
    print("arada")
```

`if` sadece true ya da false ister. Boş liste kontrolü için `len(xs) == 0` yaz.

## Döngüler

Tek döngü var, üç hali:

```geer
for i in 1..3:
    print(i)

n = 10
for n > 0:
    n -= 3

for:
    n += 1
    if n == 5:
        break
```

- `1..3` aralığında iki uç da dahildir: 1, 2, 3.
- `break` döngüden çıkar, `continue` sıradaki tura geçer.
- `for` satırındaki isim o döngüye aittir. Sonrası için değeri başka bir isme koy.
- Sıra numarası da gerekiyorsa `for i, name in names:` yaz.

## Listeler

```geer
names = ["Grace", "Ada"]
names.append("Alan")

print(names[0], names[-1], names[0..1], len(names))
names = names.sort()
print("Ada" in names, names.join(", "))
```

- Saymaya 0'dan başlanır, `-1` sonuncusudur.
- `sort`, `reverse`, `shuffle` yeni liste verir. `append`, `insert`, `pop`, `remove`, `remove_at` listenin kendisini değiştirir.
- Liste başka isme verilince kopyalanmaz, ikisi aynı listedir. Kopya için `names.copy()`.

## Sözlükler ve kayıtlar

```geer
ages = {"Ada": 36, "Alan": 41}
ages["Grace"] = 85
for name, age in ages:
    print(name, age)

user = {name: "Ada", age: 21}
user.age += 1
print(user.name, user)
```

Anahtar tırnaklıysa sözlük, düz isimse kayıttır. Sözlük büyüyüp küçülür, kaydın alanları sabittir.

## Boş değer: `none`

```geer
fn find(people, name):
    for p in people:
        if p.name == name:
            return p
    return none

ada = find([{name: "Ada", age: 36}], "Ada")
if ada != none:
    print(ada.age)

bob = find([{name: "Ada", age: 36}], "Bob")
print(bob.age or 0)
```

- `none` "burada bir şey yok" demek. İsim, liste elemanı, sözlük değeri ya da kayıt alanı none olabilir.
- none olan bir şeyi kullanmaya çalışırsan program durur ve hangisinin boş olduğunu söyler. `or` bunu da yakalar.
- Kayıtlar kendi türünden kayıt tutabilir, bağlı liste ve ağaç böyle kurulur:

```geer
fn insert(node, value):
    if node == none:
        return {value: value, left: none, right: none}
    if value < node.value:
        node.left = insert(node.left, value)
    else:
        node.right = insert(node.right, value)
    return node

tree = none
for v in [5, 3, 8]:
    tree = insert(tree, v)
print(tree.left.value, tree.right.value)
```

## Fonksiyonlar

```geer
fn area(width, height):
    return width * height

fn by_age(person):
    return person.age

print(area(3, 4), area(1.5, 2))

people = [{name: "Zed", age: 30}, {name: "Amy", age: 20}]
print(people.sort(by_age))
```

- Tip yazmazsın. Aynı fonksiyon tam sayıyla da ondalıklıyla da çalışır.
- `f(x, y)` ile `x.f(y)` aynı şeydir. Kendi fonksiyonların da nokta ile çağrılır. Bir kaydın alanında fonksiyon da tutulabilir: `r.f(y)`, kaydı argüman olarak vermeden alandaki fonksiyonu çağırır. Dosyada `f` adında bir fonksiyon varsa öncelik onundur.
- Uzun zinciri alt satırlara bölebilirsin, yeter ki satır nokta ile başlasın:

```geer
names = ["  Ada", "Bo ", "Alan"]
long = names
    .map(fn(n): n.trim())
    .filter(fn(n): len(n) > 2)
    .sort()
print(long)
```

- Fonksiyon dışarıdaki isimleri okur ama değiştiremez. Yeni değeri `return` ile verir.

## Birden fazla dosya

Aynı klasördeki her `.geer` dosyası bir modüldür. `tools.geer` dosyasında şu varsa:

```geer
limit = 3

fn clean(name):
    return name.trim().lower()
```

yanındaki dosyadan şöyle kullanırsın:

```
print(tools.clean("  ADA "), tools.limit)
```

- Import yok, dosyanın adını yazman yeter. Çalıştırırken sadece ana dosyayı ver: `geer run main.geer`
- Kullanılan dosyanın fonksiyon dışındaki satırları bir kez, ana dosyadan önce çalışır.
- Başka dosyadaki bir ismi okursun ama değiştiremezsin.
- Hata başka dosyadaysa mesaj onun adıyla başlar: `tools.geer, satır 4: ...`

## Baytlar ve bit işlemleri

```geer
data = bytes("Geer")
print(data, data[0], len(data))
print(bytes([71, 101]) + bytes([0]) * 2)
print(data.dump())

flags = 0b1010
print(flags & 0b0010, flags | 1, flags ^ 0xff, ~flags, 1 << 4, 256 >> 2)
print(flags.binary(), 255.hex(), int("ff", 16))

size = bytes.pack(258, 4)
print(size, size.unpack())
```

- `bytes` ham veridir: resim, ağ paketi, şifreli metin. Her elemanı 0 ile 255 arasında bir sayıdır.
- `text(data)` baytları metne çevirir. Metin değilse hata verir, `or` ile yakalarsın.
- Baytlar yerinde değişmez. Değiştirmek için `data.list()` ile listeye çevir, sonra `bytes(...)` ile geri dön.
- `pack` sayıyı baytlara böler, büyük basamak önce gelir. Tersi için `pack_little` var.

## Socket

```geer
server = net.listen(0)
client = net.connect("127.0.0.1", server.port())
visitor = server.accept()

client.send("merhaba\n")
print(visitor.read_line())
visitor.send(bytes([1, 2, 3]))
print(client.read(3))

client.close()
visitor.close()
server.close()
```

- `net.listen(8080)` sadece kendi bilgisayarına açıktır. Ağdaki herkese açmak için `net.listen("0.0.0.0", 8080)` yaz.
- `for client in server:` gelen ziyaretçileri sırayla verir. Hepsine aynı anda bakmak için `server.serve(f)` kullan.
- `read()` gelen parçayı verir, boş bayt karşı tarafın bitirdiğini söyler. `read(4)` tam 4 bayt, `read_line()` bir satır, `read_all()` kapanana kadar her şeyi okur.
- Okuma 30 saniyede bir şey gelmezse hata verir. `client.timeout(5)` ile değiştirirsin.
- `net.connect_secure(host, 443)` şifreli bağlantı açar ve sertifikayı kontrol eder.
- UDP için `net.udp()`: `send(host, port, veri)`, `read()`, `reply(veri)`.

## İsimsiz fonksiyonlar ve varsayılan değerler

```geer
people = [{name: "Zed", age: 30}, {name: "Amy", age: 20}]
print(people.sort(fn(p): p.age).map(fn(p): p.name))
print(people.filter(fn(p): p.age > 25))

fn greet(name, greeting = "Merhaba"):
    return "{greeting} {name}"

print(greet("Ada"), greet("Ada", "Selam"))
```

- İsimsiz `fn` tek satırdır ve sadece hazır fonksiyonların içinde kullanılır. Etrafındaki isimleri görür.
- Varsayılan değer düz bir değer olur: sayı, metin, `none`, liste. Varsayılan liste her çağrıda sıfırdan oluşur.

## Aynı anda birden fazla iş

```geer
fn check(host):
    time.sleep(0.2)
    return "{host} tamam"

print(["a", "b", "c"].together(check))

job = start(fn(): check("arka plan"))
print("beklemeden devam")
print(job.wait())
```

- `together` listedeki her eleman için fonksiyonu aynı anda çalıştırır, sonuçları sırasıyla verir. En çok 100 tanesi birlikte çalışır, sınırı sen de verebilirsin: `xs.together(f, 10)`
- `start` işi arka planda başlatır. `wait()` sonucu bekler, `done()` bitip bitmediğini söyler. Program, başlayan işler bitmeden kapanmaz.
- İşler sadece beklerken sıra değiştirir: ağ, dosya indirme, `time.sleep`. Bu yüzden ortak listeler bozulmaz, kilit gerekmez. Ağır hesaplar ise hızlanmaz.
- Kendi socket sunucun için: `server.serve(ziyaretci_fonksiyonu)`

## Web sunucusu

```geer
notes = []

fn answer(request):
    path = request.path()
    if path == "/":
        return web.html("<h1>{len(notes)} not</h1>")
    if path == "/add":
        notes.append(request.query("text") or "boş")
        return web.redirect("/")
    if path == "/notes":
        return web.json(notes)
    return web.reply(404, "Burada bir şey yok")

web.serve(8080, answer)
```

- `web.serve(8080, f)` sadece kendi bilgisayarına açıktır. Ağa açmak için `web.serve("0.0.0.0", 8080, f)` yaz.
- Fonksiyon düz bir değer de döndürebilir: metin düz yazı, kayıt ve liste JSON, `none` ise 404 olur.
- Ziyaretçinin yazdığını sayfaya koyarken `web.escape(...)` kullan, yoksa sayfana kod sokabilir.
- Bir istekte hata çıkarsa ziyaretçi 500 görür, hatayı sen terminalde görürsün, sunucu devam eder.

## Desenler: `regex`

```geer
line = "2026-12-23 ERROR 10.0.0.7"
print(regex.test(line, r"ERROR|WARN"))
print(regex.find(line, r"\d+\.\d+\.\d+\.\d+") or "yok")
print(regex.find_all(line, r"\d+"))
print(regex.replace(line, r"\d", "#"))
```

`r"..."` içinde `\` ve `{ }` özel anlam taşımaz. Desenleri ve Windows yollarını böyle yaz: `r"C:\new"`

## Parola ve şifreleme

```geer
stored = crypto.hash_password("gizli parola")
print(crypto.check_password("gizli parola", stored))

secret = crypto.encrypt("çok gizli", "anahtar")
print(text(crypto.decrypt(secret, "anahtar")))
```

- Parolayı asla düz saklama, `hash_password` sonucunu sakla. Aynı parola her seferinde farklı görünür.
- `encrypt` AES-256-GCM kullanır. Yanlış parola ya da değiştirilmiş veri açılmaz, hata verir.

## Hata yakalama: `or`

```geer
age = int(input("Yaş: ")) or 0
notes = file.read("notes.txt") or ""
file.delete("old.txt") or print("Silinemedi: {error()}")

fn half(n):
    if n % 2 != 0:
        fail("{n} çift değil")
    return n // 2

print(half(7) or -1)
```

- Soldaki iş başarısız olursa sağdaki değer kullanılır.
- `fail("...")` kendi hatanı başlatır, `error()` son yakalanan hatanın mesajını verir.
- `or none` hatayı boş değere çevirir: `n = int(cevap) or none`
- true/false değerler arasında `or` bildiğin "veya"dır.

## Her zaman hazır fonksiyonlar

| Konu | Fonksiyonlar |
| --- | --- |
| Ekran | `print` `write` `input` |
| Çevirme | `int` `number` `text` `bytes` `bool` |
| Sayı | `abs` `round` `min` `max` `sum` `random` |
| Liste | `len` `append` `insert` `pop` `remove` `remove_at` `find` `sort` `reverse` `map` `filter` `together` `unique` `split` `join` `pick` `shuffle` `copy` |
| Sözlük | `len` `keys` `values` `remove` |
| Akış | `fail` `error` `exit` `start` `wait` `done` |

`number` ondalıklı, `int` tam sayı verir. `write` alt satıra geçmeden yazar.

## Modüller

Import yok, adını yazman yeter.

| Modül | İçindekiler |
| --- | --- |
| `text` | `upper` `lower` `title` `trim` `split` `join` `lines` `words` `chars` `replace` `starts_with` `ends_with` `count` `pad_left` `pad_right` `is_digits` `is_letters` `code` `char` `fixed` `hex` `binary` `wrap` `table` |
| `bytes` | `hex` `from_hex` `base64` `from_base64` `list` `join` `pack` `unpack` `pack_little` `unpack_little` `starts_with` `ends_with` `dump` |
| `file` | `read` `read_bytes` `lines` `write` `append` `exists` `is_folder` `size` `changed` `temp_folder` `delete` `list` `walk` `make_folder` `move` `copy` `name` `folder` `kind` `join` |
| `web` | `get` `get_bytes` `post` `request` `status` `download` `serve` `html` `json` `reply` `redirect` `file` `escape` |
| istek (`request`) | `path` `method` `query` `form` `header` `cookie` `body` `json` `address` |
| web cevabı (`web.request`) | `status` `text` `bytes` `json` `header` `headers` `address` |
| `url` | `encode` `decode` `parse` `query` `build` `join` |
| `csv` | `read` `write` `parse` `text` `maps` |
| `zip` | `list` `read` `extract` `create` `pack` `unpack` |
| `stats` | `mean` `median` `variance` `deviation` `percentile` `correlation` `count` |
| `color` | `red` `green` `yellow` `blue` `magenta` `cyan` `gray` `bold` `underline` |
| `regex` | `test` `find` `find_all` `groups` `replace` `split` `escape` |
| `json` | `parse` `text` |
| `time` | `now` `timer` `sleep` `date` `clock` `year` `month` `day` `format` `parse` `add_days` `days_between` `weekday` |
| `math` | `pi` `e` `sqrt` `sin` `cos` `tan` `asin` `acos` `atan` `atan2` `exp` `log` `log2` `log10` `floor` `ceil` `gcd` |
| `crypto` | `sha256` `sha512` `sha1` `md5` `hmac` `file_sha256` `token` `random_bytes` `hash_password` `check_password` `encrypt` `decrypt` `base64` `from_base64` `hex` `from_hex` |
| `system` | `args` `env` `os` `cores` `folder` `home` `run` |
| `net` | `connect` `connect_secure` `listen` `udp` `is_open` `open_ports` `lookup` `my_ip` |
| bağlantılar | `send` `read` `read_line` `read_all` `close` `timeout` `address` `accept` `serve` `port` `reply` `sender` `sender_port` |

- `file.move` ve `file.copy` var olan dosyanın üstüne yazmaz. `file.write` yazar.
- `file.delete` tek dosya ya da boş klasör siler, dolu klasörü silmez.
- `text` fonksiyonları metnin üstünde de çalışır: `name.upper()`.
- Terminalde `geer lib` hepsini listeler, `geer lib csv` tek modülün kullanımını gösterir. İnternet gerekmez.

### Tablolar, istatistik ve arşiv

```geer
csv.write("notlar.csv", [["ad", "not"], ["Ada", "90"], ["Alan", "70"]])
rows = csv.maps(file.read("notlar.csv"))
scores = rows.map(fn(r): int(r["not"]))
print(stats.mean(scores), stats.median(scores))
print(text.table(csv.read("notlar.csv")))
print(stats.count("abracadabra".chars()))

zip.create("yedek.zip", ["notlar.csv"])
print(zip.list("yedek.zip"))
zip.extract("yedek.zip", "eski")
```

- Türkçe Excel noktalı virgül kullanır, ayracı sona yaz: `csv.read("a.csv", ";")`
- `csv.maps` ilk satırı sütun adı sayar ve her satırı sözlük yapar.
- `stats.variance` ve `stats.deviation` örneklem formülünü kullanır, yani `n - 1`'e böler. Python'daki `stdev` ile aynıdır.
- `zip.extract` var olan dosyanın üstüne yazmaz. İçinde `../` gibi klasörden kaçan bir isim olan arşivi hiç açmaz.
- `zip.pack` ve `zip.unpack` tek bir veriyi gzip ile küçültür ve geri açar.
- `color.red("dikkat")` sadece terminalde renk verir. Çıktı dosyaya giderse düz metin kalır.

### Ayrıntılı web isteği

```geer
fn ask(address):
    answer = web.request("GET", address, {"Accept": "application/json"}, "", 5)
    if answer.status() != 200:
        return "sunucu {answer.status()} dedi"
    return answer.header("Content-Type") or "tür yok"

print(ask("example.com") or error())
print(url.build("https://example.com/ara", {"q": "geer dili"}))
print(url.parse("https://example.com:8080/a?x=1")["port"])
```

- Sıra şöyle: yöntem, adres, başlıklar, gövde, en çok kaç saniye bekleneceği. Son üçünü yazmak zorunda değilsin.
- `web.get` 404 gelince hata verir. `web.request` ise cevabı olduğu gibi verir, `status()` ile sen bakarsın.

## Go'nun kütüphanesi: `go.`

Go ile gelen standart kütüphanenin tamamına yakını Geer'de de hazır. Kural tek: Go kodunda ne yazıyorsa başına `go.` koy. `strings.Repeat` olur `go.strings.Repeat`.

```geer
print(go.strings.Repeat("ab", 3))
print(go.sha256.Sum256("merhaba").hex())
print(go.big.NewInt(2).Exp(go.big.NewInt(2), go.big.NewInt(200), none))

start_day = go.time.Date(2026, 12, 25, 0, 0, 0, 0, go.time.UTC)
print(start_day.AddDate(0, 0, 100).Format("02.01.2006"))

b = go.strings.Builder()
b.WriteString("satır satır ")
b.WriteString("büyüyen metin")
print(b.String())
```

Ne var, nasıl kullanılır:

```
geer lib                 bütün modüller ve paketler
geer lib strings         bir paketin fonksiyonları
geer lib http.Client     bir tür
geer lib sha256          adını bildiğin bir şey
```

Çağrı doğrudan Go çağrısına dönüşür, arada çevirmen yoktur. Bu yüzden hız Go'nun hızıdır.

| Go'da | Geer'de |
| --- | --- |
| `(sonuç, error)` | sadece sonuç gelir. Hata olursa program durur ya da `or` yakalar: `go.strconv.Atoi(x) or 0` |
| `(sonuç, ok)` | sonuç ya da `none`: `go.os.LookupEnv("HOME") or "-"` |
| birden fazla sonuç | kayıt: `go.strings.Cut("a=b", "=").after` |
| `nil` | `none` |
| `[]byte` | bayt. Metin verirsen kendisi çevirir |
| `io.Reader` | metin ya da bayt da olur: `go.csv.NewReader("a,b")` |
| `func(...)` | kendi fonksiyonun ya da `fn(x): ...` |
| `http.Client{Timeout: x}` | `go.http.Client({Timeout: x})` |
| `var b strings.Builder` | `b = go.strings.Builder()` |
| `5 * time.Second` | `5 * go.time.Second` |
| `f.Read(p)` | `f.Read(1024)`, okuduğu baytları verir |

- Adı iki pakette birden geçenlerde yolu tam yaz: `go.crypto.rand.Text()`, `go.math.rand.v2.IntN(6)`.
- Büyük sayılar ve zamanlar `==` ve `<` ile karşılaştırılır: `go.time.Now() > last`
- Go'dan gelen bir listeyi değiştirmek Go'daki aslını değiştirmez. `cmd.Args.append(...)` yazarsan Geer uyarır, doğrusu: `cmd.Args = cmd.Args + ["-l"]`
- Kanal (`chan`) ve sayıya işaretçi isteyen fonksiyonlar yok. Sayıları az, `geer lib` paketin sonunda gösterir.
- Geer'in kendi modülünde olan iş için onu kullan, daha kısadır: `file.read(...)`, `json.parse(...)`, `web.get(...)`.

## JSON

```geer
data = json.parse("""{{"name": "Ada", "langs": ["Geer", "Go"]}}""")
name = text(data.name)
for lang in data.langs:
    print(name, lang)
city = text(data.city) or "bilinmiyor"

file.write("out.json", json.text({name: name, city: city}))
```

JSON'dan gelen değerle hesap yapmadan önce türünü söyle: `int(data.age)`, `number(...)`, `text(...)`.

## Python'dan gelenler için

| Python | Geer |
| --- | --- |
| `def` | `fn` |
| `elif` | `else if` |
| `while x < 5:` | `for x < 5:` |
| `range(1, 4)` | `1..3` |
| `xs[0:2]` | `xs[0..1]` |
| `f"{x}"` | `"{x}"` |
| `try / except` | `or` |
| `None` | `none` |
| `lambda x: x + 1` | `fn(x): x + 1` |
| `import tools` | gerekmez, `tools.f()` yaz |
| `b"abc"` | `bytes("abc")` |
| `xs.sort()` | `xs = xs.sort()` |
| `s.strip()` | `s.trim()` |
| `statistics.mean(xs)` | `stats.mean(xs)` |
| `Counter(xs)` | `stats.count(xs)` |

## Henüz olmayanlar

Sınıf, küme (set), paket ve grafik desteği yok. Modüller aynı klasörde olmalı.
