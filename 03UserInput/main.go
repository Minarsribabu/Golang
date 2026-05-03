package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("User Input hands-on")
	// reading user input is achieved by bufio
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter Name: ")
	name, _ := reader.ReadString('\n')
	fmt.Print("Enter Age: ")
	age, _ := reader.ReadString('\n')
	fmt.Printf("Name: %s, Age: %s", name, age)
}
