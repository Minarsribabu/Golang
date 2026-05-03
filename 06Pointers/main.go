package main

import "fmt"

// a pointer is direct reference to the memory address.
// pointers asures that the actual values are being passed, and no faultness.
func main() {
	fmt.Println("Pointers hand-on")
	// pointer creation
	var ptr *int
	fmt.Println("Default value of pointer is: ", ptr) // nil
	num := 23
	var ptr1 = &num // & used for storing the reference of a variable to a pointer variable
	fmt.Println("Pointer value : ", ptr1)
	// dereferencing a pointer
	fmt.Println("Dereferenced pointer value: ", *ptr1)

	// changing the value of num using pointer
	*ptr1 = *ptr1 + 2
	fmt.Println("New Value is: ", num)
}
