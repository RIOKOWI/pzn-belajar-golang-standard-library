package main

import (
	"bufio"
	"os"
)

func main() {
	writer := bufio.NewWriter(os.Stdout) // tampilin ke terminal aje
	_, _ = writer.WriteString("kokowi\n3 periode\n") // isi writer
	_, _ = writer.WriteString("kungfu\nfafa") // isi writer
	writer.Flush(); // kirim perubahan

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run bufio-writer.go
	// kokowi
	// 3 periode
	// kungfu
	// fafa
}