


/*

Example 1:

package main

import "fmt"

var a = 10

func main(){
     
	fmt.Println("Hello Init Function")
   
}

func init() {
	fmt.Println("I am the first function that is executed first")
}


Output: 
I am the first function that is executed first
Hello Init Function


*/


/*

Example 2 :

package main

import "fmt"

var a = 10

func main(){
     fmt.Println(a)
}

func init() {
	fmt.Println(a)
	a = 20
}

Output: 
10
20

*/
