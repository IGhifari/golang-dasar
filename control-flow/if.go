package main

import "fmt"

func main() {
	name := "Ghifari"
	if name == "Ghifari" {
		fmt.Println("Hello Ghifari")
	}else if name == "Bima"{
		fmt.Println("Hello Bima")
	} else{
		fmt.Println("Hi")
	}

	//Short Statement
	if length := len(name); length > 4{
		fmt.Println("Nama terlalu panjang")
	}else{
		fmt.Println("Nama sudah benar")
	}
}