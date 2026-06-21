package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Args)
	fmt.Print("enter your name")
	var name string 
	fmt.Scanln(&name)
	fmt.Println("Hello" , name);

}
