package main

import (
	"fmt"
	"strconv"
)

func main() {
	boolean, err := strconv.ParseBool("true"); // ubah string ke boolean, mengembalikan 2 param

	if err == nil { // jika gak ada error/nil/nihil
		fmt.Println(boolean) // tampilkan hasilnya
	} else {
		fmt.Print("error nih: ", err.Error()); // jika ada tampilin errornya
	}
	
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run strconv.go
	// true
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run strconv.go
	// error nih: strconv.ParseBool: parsing "salah": invalid syntax {gak cocok}

	
	result, err := strconv.Atoi("6000"); // ubah string ke integer, mengembalikan 2 param

	if err == nil { // jika gak ada error/nil/nihil
		fmt.Println(result) // tampilkan hasilnya
	} else {
		fmt.Print("error nih: ", err.Error()); // jika ada tampilin errornya
	}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run strconv.go
	// true
	// 6000
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run strconv.go
	// true
	// error nih: strconv.Atoi: parsing "paok": invalid syntax

	binary := strconv.FormatInt(999, 2); // integer ke binary
	fmt.Println(binary)
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run strconv.go
	// true
	// 6000
	// 1111100111

	toString := strconv.Itoa(666)
	fmt.Println(toString);
	
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run strconv.go
	// true
	// 6000
	// 1111100111
	// 666
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> 
}
