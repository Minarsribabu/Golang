package main

import "fmt"

func main() {
	fmt.Println("Struct Hands-on...")
	// No Classes and Inheritence in Go

	// creating a obj for structure
	var Minar = Userex{"Minar", 17, true, "minar@gmail.com"}
	fmt.Println(Minar)
	// formatting
	fmt.Printf("Minar details are \n%+v", Minar)
	// accessing each data member from the structure
	fmt.Printf("\nName is : %v and Mail is %v", Minar.Name, Minar.Email)
}

// since there is no classes in Go,we use Structure.
// to create a structure, we use this syntax.
// type StructName struct.
// type-> , StructName-> first letter is Capital, so which is Public and accessed over the prg, struct is the keyword/ datatype of the variable(StructName)

type Userex struct {
	Name   string
	Age    int
	Status bool
	Email  string
}
