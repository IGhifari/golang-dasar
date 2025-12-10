package main

import (
	"fmt"
)

func main() {
	name := "Ghifari"

	switch name {
	case "Ghifari":
		fmt.Println("Haii Ghifari")
	case "Bima":
		fmt.Println("Haii Bima")
	default:
		fmt.Println("Haii")
	}


	//Switch Short Statement
	switch length := len(name); length > 5{
	case true:
		fmt.Println("Nama terlalu panjang")
	case false:
		fmt.Println("Nama sudah benar")
	}

	//Switch Tanpa Kondisi
	length := len(name)
	switch{
	case length > 10:
		fmt.Println("Nama terlalu panjang")
	case length > 5:
		fmt.Println("Nama lumayan panjang")
	default:
		fmt.Println("Nama sudah benar")
	}
}