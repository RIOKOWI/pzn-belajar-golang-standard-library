package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args // menangkap argumen yang dikirimkan saat program di run

	for _, arg := range args {
		fmt.Println(arg);
	}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run os.go rio achyar
	// C:\Users\owi\AppData\Local\go-build\be\be0600f5437c31f73403b46b4edfd3ea2e99795a041b79f663d04f5dea8b2b06-d\os.exe
	// rio
	// achyar

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run os.go "rio achyar"
	// C:\Users\owi\AppData\Local\Temp\go-build1821638276\b001\exe\os.exe
	// rio achyar


	hostName, err := os.Hostname() // Hostname() mengembalikan 2 param
	if err == nil { // jika gak ada error
		fmt.Println(hostName) // tampilin hostname nya
	} else {
		fmt.Println("Error", err.Error()) // jika ada tampilin error nya
	}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run os.go
	// C:\Users\owi\AppData\Local\Temp\go-build3373100440\b001\exe\os.exe {os.Args}
	// DESKTOP-T9L9NIF {os.Hostname()}
}