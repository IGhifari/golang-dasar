package main


import (
	"fmt"
	"belajar-golang-dasar/helper"
)


func main()  {
	result := helper.SayHello("Ghifari")
	fmt.Println(result)

	application := helper.Application
	fmt.Println(application)
}