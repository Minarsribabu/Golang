package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Print("Whats the Cost of Pizza: ")
	reader := bufio.NewReader(os.Stdin)
	pizzaCost, _ := reader.ReadString('\n')
	fmt.Print("Whats the discount?: ")
	discount, _ := reader.ReadString('\n')
	Cost, err := strconv.ParseFloat(strings.TrimSpace(pizzaCost), 64)
	if err != nil {
		fmt.Println("Error converting pizza cost: ", err)
	} else {
		fmt.Println("the cost is: ", Cost)
	}
	DiscountCost, err := strconv.ParseFloat(strings.TrimSpace(discount), 64)
	if err != nil {
		fmt.Println("Error converting Discount cost: ", err)
	} else {
		fmt.Println("the Discount is: ", DiscountCost)
	}
	FinalCost := Cost - (Cost*DiscountCost)/100
	fmt.Println("Final Cost is: ", FinalCost)
}
