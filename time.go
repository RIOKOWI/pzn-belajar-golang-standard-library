package main

import (
	"fmt"
	"time"
)

func main() {
	waktuPaskem := time.Now();
	fmt.Println(waktuPaskem.Local());
	
	utc := time.Date(2004, time.November, 23, 0, 0, 0, 0, time.UTC);
	fmt.Println(utc);

	formatter := "2006-01-02 15:04:05" // value template dari go jangan asal ubah, format RFC399
	valueUser := "2026-04-23 19:06:08"; // target yang mau di format
	timeFormatResult, err := time.Parse(formatter, valueUser); // ubah value string ke time.Time
	if err == nil { // kalo error nya gak ada/nil/nihil
		fmt.Println(timeFormatResult) // tampilin hasil format nya
	} else {
		fmt.Println("error:", err.Error())	// kalo ada error tampilin errornya 
	}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run time.go
	// 2026-12-18 23:56:54.4709681 +0700 +07 {lihat waktu local komputer kita}
	// 2004-11-23 00:00:00 +0000 UTC {melihat format waktu utc}
	// 2026-04-23 19:06:08 +0000 UTC {ubah/parse string ke time.Time format RFC399}



}