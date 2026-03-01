package main

import "fmt"


func main() {
	x := 4
	fmt.Println("Duck DB")
	{
		x := 3
		fmt.Printf("I'm a formatted duck, %d\n", x)
	}
	fmt.Println(x)
}
