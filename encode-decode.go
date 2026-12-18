package main

import (
	"encoding/base64"
	"fmt"
)

func main() {
	encode := base64.StdEncoding.EncodeToString([]byte("Rio Achyar ooooooooo")) // encode ke base64 
	fmt.Println(encode);

	decode, err := base64.StdEncoding.DecodeString(encode) // decode value encode
	if err == nil { // jika tidak ada error/nihil error
		fmt.Println(string(decode)) // tampilkan hasil decode by string
	} else {
		fmt.Println("error :", err.Error()); // jika ada tampilkan pesan error nya
	}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run encode-decode.go
	// UmlvIEFjaHlhciBvb29vb29vb28=
	// Rio Achyar ooooooooo
}