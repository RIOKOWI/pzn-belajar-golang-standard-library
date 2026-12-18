package main

import (
	"fmt"
	"regexp"
)

func main() {
	regex := regexp.MustCompile(`r([a-z])o`) // diawali dengan huruf r, pada bagian tengah bebas huruf a-z(except uppercase), diakhiri dengan o

	fmt.Println(regex.MatchString("rio"))
	fmt.Println(regex.MatchString("reo"))
	fmt.Println(regex.MatchString("rOo"))
	fmt.Println(regex.FindAllString("rio reo roo ree r1o", 10)) // tampilkan semua string yang cocok dengan regex maximal tampilkan 19 aja

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run regexp.go
	// true
	// true
	// false {karna ada uppercase nya}
	// [rio reo roo]

}