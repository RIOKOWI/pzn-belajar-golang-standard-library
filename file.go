package main

import (
	"os"
)

func createNewFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0777) // (namefile, flag/method, permission)

	if err != nil {
		return err
	}
	defer file.Close() // tutup file agar tidak ada memory leak
	file.WriteString(message)
	return nil
}

func main() {
	createNewFile("assets/go.log", "nge test file manip");
}