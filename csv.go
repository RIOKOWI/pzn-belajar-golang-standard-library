package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func main() {
	csvRaw := "rio,achyar,oke\n" + // aslinta tabel tapi dengan pemisah koma
		"resbob,adimas,firdaus\n" +
		"di,hack,amba"

	reader := csv.NewReader(strings.NewReader(csvRaw)) // variabel untuk ubah csv ke string slice without coma

	for { // perulangan yang tiada henti karna tidak ada condition
		record, err := reader.Read(); // jalankan method bacaan
		if err == io.EOF { // jika pesan error nya End Of File
			break // hentikan perulangan nya
		}
		fmt.Println(record) // lalu tampilkan hasilnya
	}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run csv.go                                 
	// [rio achyar oke]
	// [resbob adimas firdaus]
	// [di hack amba]
}