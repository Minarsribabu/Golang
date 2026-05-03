package main

import "fmt"

func main() {
	fmt.Println("Variables hands-on")
	var username = "Minar"
	fmt.Println(username)
	fmt.Printf("Type of %s is: %T\n", username, username)

	var age = 20
	fmt.Println(age)
	fmt.Printf("Type of %d is: %T\n", age, age)

	var isStudent = true
	fmt.Println(isStudent)
	fmt.Printf("Type of %t is %T\n", isStudent, isStudent)
}
