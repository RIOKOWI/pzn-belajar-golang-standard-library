# Go-Lang Standard Library
- [https://docs.google.com/presentation/d/1w5QbuY3HkWYeDrNVkf1s-xuxxsn50mFYGiKI1a6hfMs](https://docs.google.com/presentation/d/1w5QbuY3HkWYeDrNVkf1s-xuxxsn50mFYGiKI1a6hfMs)

---

# My Learning Curve
1. [https://github.com/RIOKOWI/pzn-belajar-golang-dasar](https://github.com/RIOKOWI/pzn-belajar-golang-dasar)
2. [https://github.com/RIOKOWI/pzn-belajar-golang-standard-library](https://github.com/RIOKOWI/pzn-belajar-golang-standard-library)
3. [https://github.com/RIOKOWI/pzn-belajar-golang-modules](https://github.com/RIOKOWI/pzn-belajar-golang-modules)
4. [https://github.com/RIOKOWI/pzn-belajar-golang-unit-test](https://github.com/RIOKOWI/pzn-belajar-golang-unit-test)
5. [https://github.com/RIOKOWI/pzn-belajar-golang-goroutines](https://github.com/RIOKOWI/pzn-belajar-golang-goroutines)
6. [https://github.com/RIOKOWI/pzn-belajar-golang-context](https://github.com/RIOKOWI/pzn-belajar-golang-context)
7. [https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql](https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql)
8. [https://github.com/RIOKOWI/pzn-belajar-golang-embed](https://github.com/RIOKOWI/pzn-belajar-golang-embed)
9. [https://github.com/RIOKOWI/pzn-belajar-golang-web](https://github.com/RIOKOWI/pzn-belajar-golang-web)
10. [https://github.com/RIOKOWI/pzn-belajar-golang-http-router](https://github.com/RIOKOWI/pzn-belajar-golang-http-router)
11. [https://github.com/RIOKOWI/pzn-belajar-golang-json](https://github.com/RIOKOWI/pzn-belajar-golang-json)
12. [https://github.com/RIOKOWI/pzn-belajar-golang-restful-api](https://github.com/RIOKOWI/pzn-belajar-golang-restful-api)
13. [https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection](https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection)
14. [https://github.com/RIOKOWI/pzn-belajar-golang-logging](https://github.com/RIOKOWI/pzn-belajar-golang-logging)
15. [https://github.com/RIOKOWI/pzn-belajar-golang-generics](https://github.com/RIOKOWI/pzn-belajar-golang-generics)
16. [https://github.com/RIOKOWI/pzn-belajar-golang-database-migration](https://github.com/RIOKOWI/pzn-belajar-golang-database-migration)
17. [https://github.com/RIOKOWI/pzn-belajar-golang-validation](https://github.com/RIOKOWI/pzn-belajar-golang-validation)
18. [https://github.com/RIOKOWI/pzn-belajar-golang-viper](https://github.com/RIOKOWI/pzn-belajar-golang-viper)
19. [https://github.com/RIOKOWI/pzn-belajar-golang-fiber](https://github.com/RIOKOWI/pzn-belajar-golang-fiber)
20. [https://github.com/RIOKOWI/pzn-belajar-golang-gorm](https://github.com/RIOKOWI/pzn-belajar-golang-gorm)
21. [https://github.com/RIOKOWI/pzn-belajar-golang-redis](https://github.com/RIOKOWI/pzn-belajar-golang-redis)

---

# Standard Library
## Standard Library
- Go-Lang, selain merupakan bahasa pemrograman, Go-Lang juga menyediakan Standard Library (package bawaan) tanpa harus menggunakan package dari luar buatan orang lain
- Contoh pada Kelas Go-Lang Dasar, kita sudah belajar package bernama fmt atau errors
- Selain package tersebut, sebenarnya masih banyak package lainnya yang bisa kita gunakan
- Pada materi ini, kita akan coba bahas lebih detail package-package yang terdapat sebagai Standard Library di Go-Lang yang sering digunakan saat kita membuat aplikasi
- [https://pkg.go.dev/std](https://pkg.go.dev/std)


---


# Package fmt
## Package fmt
- Sebelumnya kita sudah sering menggunakan package fmt dengan menggunakan function Println
- Selain Println, masih banyak function yang terdapat di package fmt, contohnya banyak digunakan untuk melakukan format
- [https://pkg.go.dev/fmt](https://pkg.go.dev/fmt)

contoh di file :
- [fmt.go](fmt.go)

---


# Package errors
## Package errors
- Sebelumnya kita sudah membahas tentang interface error yang merupakan representasi dari error di Go-Lang, dan membuat error menggunakan function errors.New()
- Sebenarnya masih banyak yang bisa kita lakukan menggunakan package errors, contohnya ketika kita ingin membuat beberapa value error yang berbeda
- [https://pkg.go.dev/errors](https://pkg.go.dev/errors)


## Mengecek Jenis Error
- Misal kita membuat jenis error sendiri, lalu kita ingin mengecek jenis errornya
- Kita bisa menggunakan errors.Is() untuk mengecek jenis type error nya

contoh di file :
- [errors.go](errors.go)

---

# Package os
## Package os
- Go-Lang telah menyediakan banyak sekali package bawaan, salah satunya adalah package os
- Package os berisikan fungsionalitas untuk mengakses fitur sistem operasi secara independen (bisa digunakan  disemua sistem operasi)
- [https://golang.org/pkg/os/](https://golang.org/pkg/os/)

contoh di file :
- [os.go](os.go)

---



# Package flag
## Package flag
- Package flag berisikan fungsionalitas untuk memparsing command line argument
- [https://golang.org/pkg/flag/](https://golang.org/pkg/flag/)

contoh di file :
- [flag.go](flag.go)

---

# Package strings
## Package strings
- Package strings adalah package yang berisikan function-function untuk memanipulasi tipe data String
Ada banyak sekali function yang bisa kita gunakan
- [https://golang.org/pkg/strings/](https://golang.org/pkg/strings/)


## Beberapa Function di Package strings
| Function | Kegunaan |
|---|---|
| strings.Trim(string, cutset) | Memotong cutset di awal dan akhir string |
| strings.ToLower(string) | Membuat semua karakter string menjadi lower case |
| strings.ToUpper(string) | Membuat semua karakter string menjadi upper case |
| strings.Split(string, separator) | Memotong string berdasarkan separator |
| strings.Contains(string, search) | Mengecek apakah string mengandung string lain |
| strings.ReplaceAll(string, from, to) | Mengubah semua string dari from ke to |


contoh di file :
- [strings.go](strings.go)

---

# Package strconv
## Package strconv
- Sebelumnya kita sudah belajar cara konversi tipe data, misal dari int32 ke int64
- Bagaimana jika kita butuh melakukan konversi yang tipe datanya berbeda? Misal dari int ke string, atau sebaliknya
- Hal tersebut bisa kita lakukan dengan bantuan package strconv (string conversion)
- [https://golang.org/pkg/strconv/](https://golang.org/pkg/strconv/)


## Beberapa Function di Package strconv

| Function | Kegunaan |
|---|---|
| `strconv.ParseBool(string)` | Mengubah string ke bool |
| `strconv.ParseFloat(string, bitSize)` | Mengubah string ke float64 |
| `strconv.ParseInt(string, base, bitSize)` | Mengubah string ke int64 |
| `strconv.FormatBool(bool)` | Mengubah bool ke string |
| `strconv.FormatFloat(float, fmt, prec, bitSize)` | Mengubah float64 ke string |
| `strconv.FormatInt(int, base)` | Mengubah int64 ke string |



contoh di file :
- [strconv.go](strconv.go)

---


# Package math
## Package math
- Package math merupakan package yang berisikan constant dan fungsi matematika
- [https://golang.org/pkg/math/](https://golang.org/pkg/math/)

## Beberapa Function di Package math


| Function | Kegunaan |
|---|---|
| `math.Round(float64)` | Membulatkan float64 ke bilangan terdekat |
| `math.Floor(float64)` | Membulatkan float64 ke bawah |
| `math.Ceil(float64)` | Membulatkan float64 ke atas |
| `math.Max(float64, float64)` | Mengembalikan nilai float64 paling besar |
| `math.Min(float64, float64)` | Mengembalikan nilai float64 paling kecil |


contoh di file :
- [math.go](math.go)


---


# Package container/list
## Package container/list
- Package container/list adalah implementasi struktur data double linked list di Go-Lang
- [https://golang.org/pkg/container/list/](https://golang.org/pkg/container/list/)


## Struktur Data Double Linked List
- [https://docs.google.com/presentation/d/1w5QbuY3HkWYeDrNVkf1s-xuxxsn50mFYGiKI1a6hfMs/edit?slide=id.g289ef3305ba_0_190#slide=id.g289ef3305ba_0_190](https://docs.google.com/presentation/d/1w5QbuY3HkWYeDrNVkf1s-xuxxsn50mFYGiKI1a6hfMs/edit?slide=id.g289ef3305ba_0_190#slide=id.g289ef3305ba_0_190)
- head, node, pointer

contoh di file :
- [container-list.go](container-list.go)

---

# Package container/ring
## Package container/ring

- Package container/ring adalah implementasi struktur data circular list
- Circular list adalah struktur data ring, dimana diakhir element akan kembali ke element awal (HEAD)
- [https://golang.org/pkg/container/ring/](https://golang.org/pkg/container/ring/)


## Struktur Data Circular List
- [https://docs.google.com/presentation/d/1w5QbuY3HkWYeDrNVkf1s-xuxxsn50mFYGiKI1a6hfMs/edit?slide=id.g289ef3305ba_0_209#slide=id.g289ef3305ba_0_209](https://docs.google.com/presentation/d/1w5QbuY3HkWYeDrNVkf1s-xuxxsn50mFYGiKI1a6hfMs/edit?slide=id.g289ef3305ba_0_209#slide=id.g289ef3305ba_0_209)


contoh di file :
- [container-ring.go](container-ring.go)

---

# Package sort
## Package sort

- Package sort adalah package yang berisikan utilitas untuk proses pengurutan
- Agar data kita bisa diurutkan, kita harus mengimplementasikan kontrak di interface sort.Interface
- [https://golang.org/pkg/sort/](https://golang.org/pkg/sort/)



contoh di file :
- [sort.go](sort.go)

---

## Package time
## Package time

- Package time adalah package yang berisikan fungsionalitas untuk management waktu di Go-Lang
- [https://golang.org/pkg/time/](https://golang.org/pkg/time/)


## Beberapa Function di Package time

| Function | Kegunaan |
|---|---|
| `time.Now()` | Mendapatkan waktu saat ini |
| `time.Date(...)` | Membuat objek waktu berdasarkan tanggal dan waktu yang ditentukan |
| `time.Parse(layout, string)` | Memparsing string menjadi objek waktu (`time.Time`) |


## Duration
- Saat menggunakan tipe data waktu, kadang kita butuh data berupa durasi
- Package tipe memiliki type Duration, yang sebenarnya adalah alias untuk int64
- Namun terdapat banyak method yang bisa kita gunakan untuk memanipulasi Duration


contoh di file :
- [time.go](time.go)

---

# Package reflect
## Package reflect

- Dalam bahasa pemrograman, biasanya ada fitur Reflection, dimana kita bisa melihat struktur kode kita pada saat aplikasi sedang berjalan
- Hal ini bisa dilakukan di Go-Lang dengan menggunakan package reflect
- Fitur ini mungkin tidak bisa dibahas secara lengkap dalam satu video, Anda bisa eksplorasi package reflec ini secara otodidak
- Reflection sangat berguna ketika kita ingin membuat library yang general sehingga mudah digunakan
- [https://golang.org/pkg/reflect/](https://golang.org/pkg/reflect/)



contoh di file :
- [reflect.go](reflect.go)

---


# Package regexp
## Package regexp


- Package regexp adalah utilitas di Go-Lang untuk melakukan pencarian regular expression
- Regular expression di Go-Lang menggunakan library C yang dibuat Google bernama RE2
- [https://github.com/google/re2/wiki/Syntax](https://github.com/google/re2/wiki/Syntax)
- [https://golang.org/pkg/regexp/](https://golang.org/pkg/regexp/)


## Beberapa Function di Package regexp

| Function | Kegunaan |
|---|---|
| `regexp.MustCompile(string)` | Membuat objek Regexp dari pola regular expression |
| `Regexp.MatchString(string) bool` | Mengecek apakah pola Regexp cocok dengan string |
| `Regexp.FindAllString(string, max)` | Mencari semua string yang cocok dengan pola Regexp hingga jumlah maksimum hasil yang ditentukan |


contoh di file :
- [regexp.go](regexp.go)

---

# Package encoding
## Package encoding

- Golang menyediakan package encoding untuk melakukan encode dan decode
- [https://pkg.go.dev/encoding](https://pkg.go.dev/encoding)
- Golang menyediakan berbagai macam algoritma untuk encoding, contoh yang populer adalah base64, csv dan json

contoh di file :
- [encode-decode.go](encode-decode.go)
- [csv.go](csv.go) # reader
- [csv-writer.go](csv-writer.go)

---

# Package slices
## Package slices

- Di Golang versi terbaru, terdapat fitur bernama Generic, fitur ini akan kita bahas khusus dikelas Golang Generic
- Fitur Generic ini membuat kita bisa membuat parameter dengan tipe yang bisa berubah-ubah, tanpa harus menggunakan interface kosong / any
- Salah satu package yang menggunakan fitur Generic ini adalah package slices
- Package slices ini digunakan untuk memanipulasi data di slice
- [https://pkg.go.dev/slices](https://pkg.go.dev/slices)


contoh di file :
- [slices.go](slices.go)

---

# Package path
## Package path

- Package path digunakan untuk memanipulasi data path seperti path di URL atau path di File System
- Secara default Package path menggunakan slash sebagai karakter path nya, oleh karena itu cocok untuk data URL
- [https://pkg.go.dev/path](https://pkg.go.dev/path)
- Namun jika ingin menggunakan untuk memanipulasi path di File System, karena Windows menggunakan backslash, maka khusus untuk File System, perlu menggunakan pacakge path/filepath
- [https://pkg.go.dev/path/filepath](https://pkg.go.dev/path/filepath)


contoh di file :
- [path.go](path.go)
- [file-path.go](file-path.go)

---

# Package io
## Package io
- IO atau singkatan dari Input Output, merupakan fitur di Golang yang digunakan sebagai standard untuk proses Input Output
- Di Golang, semua mekanisme input output pasti mengikuti standard package io
- https://pkg.go.dev/io 

## Reader
- Untuk membaca input, Golang menggunakan kontrak interface bernama Reader yang terdapat di package io


## Writer
- Untuk menulis ke output, Golang menggunakan kontrak interface bernama Writer yang terdapat di package io

## Implementasi IO
- Penggunaan dari IO sendiri di Golang terdapat dibanyak package, sebelumnya contohnya kita menggunakan - CSV Reader dan CSV Writer
- Karena Package IO sebenarnya hanya kontrak untuk IO, untuk implementasinya kita harus lakukan sendiri
- Tapi untungnya, Golang juga menyediakan package untuk mengimplementasikan IO secara mudah, yaitu menggunakan package bufio


contoh di file :
- [csv.go](csv.go) # reader input
- [csv-writer.go](csv-writer.go) # writer output

---

# Package bufio 
## Package bufio 

- Package bufio atau singkatan dari buffered io 
- Package ini digunakan untuk membuat data IO seperti Reader dan Writer
- [https://pkg.go.dev/bufio](https://pkg.go.dev/bufio)

contoh di file :
- [bufio.go](bufio.go) # reader
- [bufio-writer.go](bufio-writer.go)

---

# File Manipulation
## File Manipulation

- Di package os, terdapat File Management, namun sengaja ditunda pembahasannya, karena kita harus tahu dulu tentang IO
- Saat kita membuat atau membaca file menggunakan Package os, struct File merupakan implementasi dari io.- Reader dan io.Writer
- Oleh karena itu, kita bisa melakukan baca dan tulis terhadap File tersebut menggunakan Package io / bufio

## Open File

- Untuk membuat / membaca File, kita bisa menggunakan os.OpenFile(name, flag, permission)
- name berisikan nama file, bisa absolute atau relative / local
- flag merupakan penanda file, apakah untuk membaca, menulis, dan lain-lain
- permission, merupakan permission yang diperlukan ketika membuat file, bisa kita simulasikan disini : [https://chmod-calculator.com/](https://chmod-calculator.com/)


contoh di file :
- [file.go](file.go)
- [assets\go.log](assets\go.log)
- [assets\read.txt](assets\read.txt)

---

# Package Lainnya
## Package Lainnya


- Sebenernya masih ada beberapa package lainnya yang tidak akan dibahas dikelas ini
- Hal ini dikarenakan package tersebut terlalu kompleks jika harus dibahas dalam 1 chapter, oleh karena itu package-package berikut akan dibahas di kelas tersendiri, seperti :
- Package Context, Net, Testing, Template, Database, JSON dan Embed

---