# Geer'i öğren

Geer'de yalnızca on bir anahtar kelime var, bu yüzden kısa sürede öğrenilir. Her dersi oku, örneği kendin yaz, çalıştır, sonra alıştırmayı dene. Cevaplar en altta.

## 1. İlk program

`selam.geer` adında bir dosya aç ve şunu yaz:

```geer
print("Selam dünya")
```

Terminalde dosyanın olduğu klasöre gidip çalıştır:

```
geer run selam.geer
```

Ekranda şunu görürsün:

```text
Selam dünya
```

`print` parantez içindekini ekrana yazar. `#` ile başlayan satırları Geer okumaz, onlar sana not olarak kalır.

## 2. İsimler ve değerler

`=` işareti, sağdaki değeri soldaki isme koyar.

```geer
name = "Ada"
age = 21
height = 1.68

print("{name} {age} yaşında")
print("Seneye {age + 1} olacak")
```

```text
Ada 21 yaşında
Seneye 22 olacak
```

- Tırnak içindekine metin denir. Metnin içine değer koymak için `{ }` kullanılır.
- Bir isim hep aynı türden değer tutar. `age` sayıysa sonradan metin olamaz.
- `+ - * /` bildiğin dört işlem. `//` tam böler, `%` kalanı verir: `7 // 2` 3, `7 % 2` 1 eder.
- `age += 1`, `age = age + 1` demenin kısa yolu.

**Alıştırma:** Bir ürünün fiyatını ve adedini iki isme koy, toplamı yazdır.

## 3. Kullanıcıya soru sormak

`input` soruyu gösterir ve yazılan cevabı metin olarak verir.

```geer
name = input("Adın ne? ")
age = int(input("Kaç yaşındasın? ")) or 0

print("Merhaba {name}, 10 yıl sonra {age + 10} olacaksın")
```

```text
Adın ne? Kaç yaşındasın? Merhaba Ada, 10 yıl sonra 46 olacaksın
```

`int` metni tam sayıya çevirir. Kullanıcı sayı yerine harf yazarsa `or 0` devreye girer ve 0 kullanılır. Ondalıklı sayı bekliyorsan `int` yerine `number` yaz.

**Alıştırma:** İki sayı sor, toplamını yazdır.

## 4. Karar vermek

`if` bir şey doğruysa altındaki satırları çalıştırır. Satır `:` ile biter, alttaki satırlar dört boşluk içeriden yazılır.

```geer
score = 72

if score >= 85:
    print("Harika")
else if score >= 50:
    print("Geçti")
else:
    print("Kaldı")
```

```text
Geçti
```

- Karşılaştırmalar: `==` eşit, `!=` eşit değil, `<`, `>`, `<=`, `>=`.
- `=` değer verir, `==` karşılaştırır. En sık karışan ikili budur.
- Koşulları `and` (ikisi de), `or` (biri yeter) ve `not` (değilse) ile bağlarsın.

**Alıştırma:** Bir sayının çift mi tek mi olduğunu yazdır. İpucu: `%`

## 5. Tekrar etmek

Geer'de tek döngü var: `for`. Üç şekilde kullanılır.

```geer
for i in 1..3:
    print("Tur {i}")

money = 100
for money > 20:
    money -= 30
print("Kalan {money}")

n = 0
for:
    n += 1
    if n == 5:
        break
print("{n} olunca durdu")
```

```text
Tur 1
Tur 2
Tur 3
Kalan 10
5 olunca durdu
```

1. `for i in 1..3:` sırayla gezer. İki uç da dahildir.
2. `for money > 20:` koşul doğru olduğu sürece döner.
3. `for:` sonsuza kadar döner, `break` ile çıkarsın.

`continue` ise döngüden çıkmaz, kalan satırları atlayıp sıradaki tura geçer.

**Alıştırma:** 1'den 100'e kadar olan sayıların toplamını bul.

## 6. Listeler

Birden fazla değeri sırayla tutmak için liste kullanılır.

```geer
games = ["Portal", "Celeste"]
games.append("Hades")

print(games[0], len(games))
for game in games:
    print("- {game}")

print("Celeste" in games)
print(games.sort())
```

```text
Portal 3
- Portal
- Celeste
- Hades
true
["Celeste", "Hades", "Portal"]
```

- Saymaya 0'dan başlanır. `games[0]` ilk, `games[-1]` son elemandır.
- `append` sona ekler, `remove` çıkarır, `len` kaç eleman olduğunu söyler.
- `sort` listeyi değiştirmez, sıralanmış yeni bir liste verir. Saklamak için `games = games.sort()` yaz.

**Alıştırma:** Bir sayı listesindeki en büyük sayıyı ve ortalamayı yazdır. İpucu: `max`, `sum`

## 7. Sözlükler ve kayıtlar

Sözlük, bir anahtarın karşısına bir değer koyar. Telefon rehberi gibi düşün.

```geer
ages = {"Ada": 36, "Alan": 41}
ages["Grace"] = 85

print(ages["Ada"])
print(ages["Linus"] or 0)
for name, age in ages:
    print("{name}: {age}")
```

```text
36
0
Ada: 36
Alan: 41
Grace: 85
```

Kayıt ise tek bir şeyin özelliklerini toplar. Anahtarlar tırnaksız yazılır, değere nokta ile ulaşılır.

```geer
player = {name: "Ada", level: 3}
player.level += 1
print("{player.name}, seviye {player.level}")
```

```text
Ada, seviye 4
```

**Alıştırma:** `"kelebek"` kelimesinde her harfin kaç kez geçtiğini bir sözlükle say.

## 8. Fonksiyonlar

Fonksiyon, isim verdiğin bir iştir. Bir kere yazar, istediğin kadar çağırırsın.

```geer
fn area(width, height):
    return width * height

fn greet(name):
    print("Selam {name}")

print(area(3, 4))
greet("Ada")
```

```text
12
Selam Ada
```

- `fn` satırındaki isimler, fonksiyona verilen değerleri tutar.
- `return` sonucu geri verir ve fonksiyonu bitirir.
- Fonksiyon dışarıdaki isimleri okuyabilir ama değiştiremez. Yeni değeri `return` ile ver.
- `greet("Ada")` yerine `"Ada".greet()` de yazabilirsin, ikisi aynıdır.

**Alıştırma:** Verilen sayının karesini döndüren bir fonksiyon yaz.

## 9. Hatalarla başa çıkmak

Bazı işler başarısız olabilir: dosya yoktur, kullanıcı harf yazar, liste biter. `or` böyle bir durumda yedek değer verir.

```geer
notes = file.read("yok.txt") or "not bulunamadı"
print(notes)

numbers = [1, 2, 3]
print(numbers[10] or -1)
```

```text
not bulunamadı
-1
```

Program bir hatayla durursa mesajı oku: önce satır numarasını, sonra sorunu, çoğu zaman da çözümü söyler. Daha uzun anlatım için `geer explain` yaz. Mesajları Türkçe görmek için bir kere `geer lang tr` yazman yeter.

**Alıştırma:** Kullanıcı geçerli bir sayı yazana kadar soran bir program yaz. İpucu: `for:` ve `break`

## 10. Modüller

Modüller hazır alet çantalarıdır. Bir şey eklemen gerekmez, adını yazıp noktadan sonra ne istediğini söylersin.

```geer
file.write("not.txt", "Geer öğreniyorum")
print(file.read("not.txt"))

print("merhaba".upper(), "a,b,c".split(","))
print(math.sqrt(16))
print(crypto.sha256("geer")[0..7])
```

```text
Geer öğreniyorum
MERHABA ["a", "b", "c"]
4
0d1deddc
```

| Modül | Ne işe yarar |
| --- | --- |
| `file` | dosya okur, yazar, taşır |
| `text` | metinlerle uğraşır |
| `web` | internetten sayfa ve dosya çeker |
| `json` | JSON okur ve yazar |
| `time` | saat, tarih, bekleme |
| `math` | matematik |
| `crypto` | özet (hash) ve kodlama |
| `system` | bilgisayar ve komutlar |
| `net` | ağ ve portlar |
| `csv` | tablolar, Excel'in kaydettiği gibi |
| `zip` | arşivler |
| `url` | web adresleri |
| `stats` | ortalama, ortanca, sayma |
| `color` | terminalde renk |

Bir modülde ne olduğunu terminalde sorarsın: `geer lib file`. Tek başına `geer lib` her şeyi gösterir. Örnekli anlatım `REHBER.md` dosyasında.

`go.` ile çok daha fazlası gelir. Bu, Geer'in üstüne kurulduğu Go dilinin kütüphanesidir. Go kodunda ne yazıyorsa başına `go.` koyarsın.

```geer
print(go.strings.Repeat("ab", 3))
print(go.time.Date(2026, 12, 25, 0, 0, 0, 0, go.time.UTC).Weekday())
```

```text
ababab
Friday
```

## 11. Boş değer: none

Aradığın şey bulunamadığında ne döndürürsün? `none`, "burada bir şey yok" demektir.

```geer
fn find_age(people, name):
    for p in people:
        if p.name == name:
            return p.age
    return none

people = [{name: "Ada", age: 36}]
age = find_age(people, "Bob")

if age == none:
    print("Bob listede yok")
print(find_age(people, "Ada") or 0)
```

```text
Bob listede yok
36
```

none olan bir şeyle iş yapmaya kalkarsan program durur ve hangisinin boş olduğunu söyler. Önce `!= none` ile kontrol et ya da `or` ile yedek değer ver.

**Alıştırma:** Bir sayı listesindeki ilk negatif sayıyı bulan, yoksa none döndüren bir fonksiyon yaz.

## 12. Programı dosyalara bölmek

Program büyüyünce fonksiyonları başka bir dosyaya taşırsın. `tools.geer` adında bir dosya aç:

```geer
fn shout(text):
    return text.upper() + "!"
```

Aynı klasördeki `main.geer` dosyasında adıyla kullan:

```
print(tools.shout("merhaba"))
```

`geer run main.geer` yazınca Geer diğer dosyayı kendisi bulur:

```text
MERHABA!
```

## 13. İki program konuşsun: socket

Ağdaki programlar socket ile konuşur. Biri dinler, diğeri bağlanır. Önce `server.geer`:

```geer
server = net.listen(9000)
print("Bekliyorum")
for client in server:
    name = client.read_line()
    client.send("Merhaba {name}\n")
    client.close()
```

Sonra başka bir terminalde `client.geer`:

```geer
c = net.connect("127.0.0.1", 9000)
c.send("Ada\n")
print(c.read_line())
c.close()
```

İkinci terminalde şunu görürsün:

```text
Merhaba Ada
```

`127.0.0.1` kendi bilgisayarının adresidir. `net.listen(9000)` sadece ona açıktır, dışarıdan kimse bağlanamaz. Sunucuyu Ctrl+C ile durdurursun.

**Alıştırma:** Sunucuya, gelen ismin kaç harf olduğunu da yazdır.

## 14. Aynı anda birden fazla iş

Bir site cevap verene kadar program bekler. On siteye bakacaksan sırayla beklemek yerine hepsine birden sorarsın.

```geer
fn visit(name):
    time.sleep(1)
    return "{name} cevap verdi"

print(["a", "b", "c"].together(visit))
```

```text
["a cevap verdi", "b cevap verdi", "c cevap verdi"]
```

Üç iş birer saniye sürüyor ama program toplam bir saniyede bitiyor. `together` fonksiyonu her eleman için aynı anda çalıştırır, sonuçları sırasıyla verir.

**Alıştırma:** `together` yerine `map` yaz ve ne kadar sürdüğüne bak.

## 15. Kendi web siten

`site.geer` adında bir dosya aç:

```geer
visits = []

fn answer(request):
    visits.append(request.path())
    if request.path() == "/":
        return web.html("<h1>Merhaba!</h1> {len(visits)}. ziyaret")
    return web.reply(404, "Burada bir şey yok")

print("http://localhost:8080 adresini aç")
web.serve(8080, answer)
```

Çalıştır, tarayıcıda `http://localhost:8080` adresini aç ve sayfayı yenile. Sayı artar. Fonksiyon her ziyaret için bir kez çalışır, döndürdüğü şey tarayıcıya gider.

**Alıştırma:** `/saat` adresi saati göstersin. İpucu: `time.clock()`

## Proje: yapılacaklar listesi

Öğrendiklerinin hepsi bu programda bir arada. İşleri dosyada saklar, yani kapatıp açınca kaybolmaz.

```geer
path = "yapilacaklar.txt"
todos = []
if file.exists(path):
    todos = file.lines(path)

for:
    for i, todo in todos:
        print("{i + 1}. {todo}")
    answer = input("Yeni iş, biten işin numarası ya da q: ").trim()
    if answer == "q":
        break
    spot = int(answer) or 0
    if 1 <= spot <= len(todos):
        done = todos.remove_at(spot - 1)
        print("Bitti: {done}")
    else if answer != "":
        todos.append(answer)
    file.write(path, todos.join("\n"))
```

Sırayla "Geer çalış", "Ekmek al", "2" ve "q" yazarsan ikinci iş biter ve listede ilki kalır.

Başkasına vermek için tek dosyaya çevir. Karşı tarafta Geer ya da Go kurulu olması gerekmez:

```
geer build yapilacaklar.geer
```

## Alıştırma cevapları

Seninki farklı olabilir. Doğru sonucu veriyorsa doğrudur.

**2. ders**

```geer
price = 25
count = 4
print("Toplam {price * count}")
```

**3. ders**

```geer
a = number(input("İlk sayı: ")) or 0
b = number(input("İkinci sayı: ")) or 0
print("Toplam {a + b}")
```

**4. ders**

```geer
n = 7
if n % 2 == 0:
    print("Çift")
else:
    print("Tek")
```

**5. ders**

```geer
total = 0
for i in 1..100:
    total += i
print(total)
```

**6. ders**

```geer
numbers = [4, 9, 2]
print(max(numbers), sum(numbers) / len(numbers))
```

**7. ders**

```geer
counts = {}
for letter in "kelebek":
    counts[letter] = (counts[letter] or 0) + 1
print(counts)
```

**8. ders**

```geer
fn square(n):
    return n * n

print(square(9))
```

**9. ders**

```geer
for:
    age = int(input("Yaşın: ")) or -1
    if age >= 0:
        break
    print("Sadece rakam yaz")
print("Yaş {age}")
```

**11. ders**

```geer
fn first_negative(numbers):
    for n in numbers:
        if n < 0:
            return n
    return none

print(first_negative([4, -2, 7]), first_negative([1]))
```

**13. ders**

Sunucudaki `client.send` satırını şununla değiştir:

```
    client.send("Merhaba {name}, ismin {len(name)} harf\n")
```

**15. ders**

`answer` fonksiyonunda, 404 satırından önce şunu ekle:

```
    if request.path() == "/saat":
        return web.html(time.clock())
```
