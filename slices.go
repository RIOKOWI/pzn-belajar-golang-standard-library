package main

import (
	"fmt"
	"slices"
)

func main() {
	str := []string{"resbob", "adimas", "firdaus", "yo"}; // masukin data ke slices string
	inte := []int{70, 80, 40, 7, 100, 32}; // masukin data ke slices int	

	fmt.Println(slices.Min(inte)) // cari nilai paling kecil
	fmt.Println(slices.Max(inte)) // cari nilai paling besar
	fmt.Println(slices.Contains(str, "resbob")) // cek nilai resbob dalam slices
	fmt.Println(slices.Index(str, "adimas")) // cek index dari value

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run slices.go
	// 7
	// 100
	// true
	// 1
}