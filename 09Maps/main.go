package main

import "fmt"

func main() {
	fmt.Println("Maps Hands-on.....")

	// to create map, we use make()
	languages := make(map[int]string)
	//assigning value for a map
	// syntax: var[key] = value
	languages[1] = "Java"
	languages[2] = "Python"
	languages[3] = "Go"
	fmt.Println(languages)

	//accessing element of map
	// syntax: variable[key]
	fmt.Println("Welcome to", languages[1], "Course")

	languages[4] = "JavaScript"
	fmt.Println("After adding new item", languages)
	//deleting an item from map
	delete(languages, 4)
	fmt.Println("after removing an Item: ", languages)

	//Iterating over a map
	for key, value := range languages {
		fmt.Println(key, value)
	}
}
