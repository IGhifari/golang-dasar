package main

import "fmt"

type Filter func (string) string //Function Type Declaration

func sayHelloWithFilter(name string, filter func(string) string ) {  //Tidak menggunakan function type declaration
	filteredName := filter(name)
	fmt.Println("Hello", filteredName)
}
func sayHelloWithFilterTypeDeclaration(name string, filter Filter ) {  //Menggunakan function type declaration
	filteredName := filter(name)
	fmt.Println("Hello", filteredName)
}

func spamFilter(name string) string  {
	if name == "Anjing"{
		return "..."
	}else{
		return name
	}
}

func main() {
	sayHelloWithFilter("Ghifari", spamFilter)

	filter := spamFilter
	sayHelloWithFilter("Anjing", filter)
}