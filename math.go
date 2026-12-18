package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(math.Round(1.60)); // bisa bulatkan ke atas atau ke bawah sesuai yang paling mendekati
	fmt.Println(math.Floor(1.60)); // bulatkan ke bawah 
	fmt.Println(math.Ceil(1.40)); // bulatkan ke atas 
	fmt.Println(math.Max(6, 10)); // return value yang paling gede
	fmt.Println(math.Min(6, 10)); // return value yang paling kecil

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run math.go
	// 2
	// 1
	// 2
	// 10
	// 6
}