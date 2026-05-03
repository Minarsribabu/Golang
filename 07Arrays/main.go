package main

import "fmt"

func main() {
	fmt.Println("Arrays hand-on")
	// syntax: var variableName [size]datatype, size is fixed and cannot be changed.
	var arr [3]int
	arr[0] = 1
	arr[2] = 3
	fmt.Println("Array values: ", arr)
	fmt.Println("Array values: ", len(arr))
	// another way of defining and initializing an array
	arr1 := [3]string{"Go", "Python", "Java"}
	fmt.Println("Array values: ", arr1)
}
