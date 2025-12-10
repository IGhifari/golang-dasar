package main


import "fmt"


//Factorial For Loop
func factorialLoop(value int) int {
	result := 1
	
	for i := value; i > 0; i-- {
		result *= i
	}

	return result
}

//Factorial Recursive
func factorialRecursive(value int) int {
	if value == 1 {
		return  1
	}else{
		return value * factorialRecursive(value - 1)
	}
}

func main()  {
	//Factorial For Loop
	fmt.Println(factorialLoop(10))

	//Factorial Recursive
	fmt.Println(factorialRecursive(10))
}