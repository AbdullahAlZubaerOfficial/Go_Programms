package main

import "fmt"

func add(num1 int, num2 int){  // a = 10, b = 20   |  num1 = 10 , num2 = 20
	sum := num1 + num2;
	fmt.Println(sum)
}

func main(){
   
	a := 10
	b := 20

	add(a,b)
   
}


/*

Example 1: 
package main

import "fmt"

func add(num1 int, num2 int){  // a = 10, b = 20   |  num1 = 10 , num2 = 20
	sum := num1 + num2;
	fmt.Println(sum)
}

func main(){
   
	a := 10
	b := 20

	add(a,b)
   
}



Example 2: 
package main

import "fmt"

// function with return value
func multiply(x int, y int) int {
	return x * y
}

func main() {
	result := multiply(5, 6)
	fmt.Println("Multiplication is:", result)
}


*/