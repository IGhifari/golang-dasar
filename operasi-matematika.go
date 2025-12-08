package main

import "fmt"


func main() {
	var a = 10
	var b = 20
	var d = 9
	var e = 4
	var c = a + b - d * e

	fmt.Println(c)

	//Augmented Assignment
	var i = 20
	i += 10 // i = i + 10
	fmt.Println(i)

	i += 6 // i = i + 5
	fmt.Println(i)

	//Unary Operator
	var j = 1
	j++
	fmt.Println(j)

	j--
	fmt.Println(j)
}