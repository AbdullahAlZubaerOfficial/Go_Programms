package main

import (
	"fmt"
	"example.com/mathlib"
)

var (
	a = 20
	b = 30
)

func main(){
     
	fmt.Println("Showing Custom Package")

	mathlib.Add(4,12)
   
}


/*

terminal -> go mod init example.com 

then : go run mathmain.go   -> output found 16


*/