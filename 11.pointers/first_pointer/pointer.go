package main
import "fmt"

func main() {
	// 1. Declare 'name' variable with string type
	name := "Go Language"
	fmt.Println("Original value of name:", name)

	// 2. Get 'name' variable memory address and assign to 'p' pointer
	var p *string = &name // & address of operator gets memory address of 'name'

	fmt.Println("Memory address of name (&name):", &name)
	fmt.Println("Value of pointer p (address):", p)

	// 3. Make pointer 'p' dereferencing and get its pointing value
	// * Dereference operator gets actual value of pointer address
	fmt.Println("Value at address p (*p):", *p) 

	// 4. Value of name after modification via pointer
	*p = "GoLang"
	fmt.Println("Value of name after modification via pointer:", name)
}