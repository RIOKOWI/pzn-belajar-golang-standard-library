package main

import "fmt"

func main() {
	name := "rio"
	age := 20
	
	// perbedaan println & printf
	fmt.Println("Hello:", name, "Umur:", age);
	fmt.Printf(`Halo %s umur %d`, name, age); // %s untuk value string, %d untuk value binary,base dan integer
}