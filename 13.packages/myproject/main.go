package main

import (
	"fmt"
	"myproject/calculator"
)

// init function which starts before main function
// Setup variables, start database connection and register in register
func init() {
	config := "LOADED"
	fmt.Println("Initializing...", config)
}

func main()  {
	sum := calculator.Add(10, 30)
	fmt.Println("The sum is:", sum)
}