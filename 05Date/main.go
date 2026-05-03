package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Welcome to Time package hands-on")

	presentDate := time.Now()
	fmt.Println("Present Date: ", presentDate)

	today := time.Now().Format("01-01-2006 Monday")
	fmt.Println("Today is: ", today)

}
