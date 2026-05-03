package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Slices hands-on")
	// Slice is a dynamic array, it can grow and shrink in size.
	var slice = []int{}
	fmt.Printf("the Type of Slice is: %T\n", slice)
	fmt.Println("size is: ", len(slice))

	var slice1 = []string{"Go", "Python", "Java"}
	fmt.Println("The values are: ", slice1)
	fmt.Println("size is: ", len(slice1))

	//append a value to the slice1
	slice1 = append(slice1, "C")
	fmt.Println("After Updation: ", slice1)
	fmt.Println("size is: ", len(slice1))

	// slicing a slice
	slice2 := slice1[1:3]
	fmt.Println("Sliced Slice: ", slice2)

	// creating a slice using make function
	slice3 := make([]int, 3)
	fmt.Println("Slice created using make function: ", slice3)
	slice3[0] = 1
	slice3[1] = 2
	slice3[2] = 3
	fmt.Println("Updated Slice: ", slice3)
	//slice3[4] = 5 // this will cause an error because the size of slice3 is 3 and we are trying to access index 4
	slice3 = append(slice3, 5, 4)
	fmt.Println("After appending: ", slice3)
	sort.Ints(slice3)
	fmt.Println("After sorting: ", slice3)

	// deleting a value from a slice, this is achieved by slicing the slice and appending the two parts together

	var index = 2 // index of the value to be deleted
	slice3 = append(slice3[:index], slice3[index+1:]...)
	fmt.Println("After Deletion: ", slice3)
}
