package main

import "fmt"


func main(){

	type noKTP string

	var ktpGhifari noKTP = "1121212"
	var contoh string = "22222222"
	var contohKtp noKTP = noKTP(contoh)

	fmt.Println(ktpGhifari)
	fmt.Println(contohKtp)
}