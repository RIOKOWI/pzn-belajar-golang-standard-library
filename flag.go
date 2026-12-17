package main

import (
	"flag"
	"fmt"
)

func main() {
	host := flag.String("hostname", "localhost", "nama host lu"); // ("nama key", "default value", "description")
	username := flag.String("username", "root", "masukin username lu"); // ("nama key", "default value", "description")
	password := flag.String("password", "root", "masukin pass lu"); // ("nama key", "default value", "description")
	port := flag.Int("port", 8080, "masukin port lu"); // ("nama key", "default value", "description")

	flag.Parse(); // untuk melakukan arsing

	fmt.Println(*host, *username, *password, *port); // karna flag mengembalikan pointer maka harus pake * asterisk untuk akses key nya


	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run flag.go
	// localhost root root 0x2c409361a0c0 {akses key ga make asterisk}
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run flag.go
	// localhost root root 8080 {akses key pake asterisk semua}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run flag.go -hostname=cungpret -username=rio -password=achyar -port=666 {jika ingin isi/ganti value dari key pake "jika ingin value ada spasi nya" }
	// cungpret rio achyar 666


}