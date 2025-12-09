package main

import "fmt"

func main() {
	// var person map[string]string = map[string]string{}

	// person["name"] = "Ghifari"
	// person["address"] = "Jakarta"

	person := map[string]string{
		"name":    "Ghifari",
		"address": "Jakarta",
	}

	fmt.Println(person)
	fmt.Println(person["name"])
	fmt.Println(person["address"])

	book := make(map[string]string)
	book["title"] = "Belajar Golang"
	book["author"] = "Ghifari"
	book["ups"] = "salah"

	fmt.Println(book)

	delete(book, "ups")

	fmt.Println(book)
}