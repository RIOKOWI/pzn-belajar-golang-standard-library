package main

import (
	"encoding/csv"
	"os"
)

func main() {
	csvWrite := csv.NewWriter(os.Stdout) // tampilkan/simpan ke terminal aja

	_ = csvWrite.Write([]string{"rio", "achyar", "oke"}) // abaikan errornya = lalu isi write
	_ = csvWrite.Write([]string{"resbob", "adimas", "firdaus"}) // abaikan errornya = lalu isi write
	_ = csvWrite.Write([]string{"di", "hack", "amba"}) // abaikan errornya = lalu isi write

	csvWrite.Flush(); // kirim perubahan

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run csv-writer.go
	// rio,achyar,oke
	// resbob,adimas,firdaus
	// di,hack,amba
}	