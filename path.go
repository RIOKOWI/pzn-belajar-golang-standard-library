package main

import (
	"fmt"
	"path"
)

func main() {
	// untuk os ynag bukan windows, yang menggunakan slash(/) bukan backslash(\)
	fmt.Println(path.Dir("hello/bob.go")) // cek directory / folder
	fmt.Println(path.Base("hello/bob.go")) // cek tree ter akhir / cek file
	fmt.Println(path.Ext("hello/bob.go")) // lihat extension file 
	fmt.Println(path.Join("bob", "mas", "daus.go")); // gabungakan path

	// 	PS C:\Users\owi\pzn-belajar-golang-standard-library> go run path.go
	// hello
	// bob.go
	// .go
	// bob/mas/daus.go
}