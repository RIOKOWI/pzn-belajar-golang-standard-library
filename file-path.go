package main

import (
	"fmt"
	"path/filepath"
)

func main() {
	// fleksibel, untuk os windows biasanya
	fmt.Println(filepath.Dir("hello/bob.go")) // cek directory / folder
	fmt.Println(filepath.Base("hello/bob.go")) // cek tree ter akhir / cek file
	fmt.Println(filepath.Ext("hello/bob.go")) // lihat extension file 
	fmt.Println(filepath.Join("bob", "mas", "daus.go")); // gabungakan path
	fmt.Println(filepath.IsAbs("C:/Users/owi/pzn-belajar-golang-standard-library")) // apakah absolute path/ root path
	fmt.Println(filepath.IsLocal("hello/bob.go")) // apakah relatve path

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run file-path.go
	// hello
	// bob.go
	// .go
	// bob\mas\daus.go
	// true
	// true
}