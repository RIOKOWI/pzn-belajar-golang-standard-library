package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Trim(" seafood ", " ")) // cut spasi di awal dan akhir " "
	fmt.Println(strings.ToLower("RESBOOOOOOBBBB")) // convert value ke lower
	fmt.Println(strings.ToUpper("resboooooobbbb")) // convert value ke upper
	fmt.Println(strings.Contains("seafoof", "foo")) // cek kata foo ada gak di value, balkan nya boolean
	fmt.Println(strings.Split("sea,food", ",")) // hapus , dan jadikan beberapa bagian slice
	fmt.Println(strings.ReplaceAll("seafood", "oo", "ii")) // replace oo jadi ii


	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run strings.go
	// seafood
	// resboooooobbbb
	// RESBOOOOOOBBBB
	// true
	// [sea food]
	// seafiid

}