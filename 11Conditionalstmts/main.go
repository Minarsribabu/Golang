package main

import "fmt"

func main() {
	fmt.Println("Welcome to the conditional statements program")

	var money = 17
	if money < 15 {
		fmt.Println("I can Buy a Fizz")
	} else if money > 15 {
		fmt.Println("I can buy, what i need")
	} else {
		fmt.Println("I can buy a Fizz and Lays packet")
	}

	// In Go, we can create variable along with condition
	if num := 0; num%2 == 0 {
		fmt.Println(num, "-> Even")
	} else {
		fmt.Println(num, "-> Odd")
	}
}
