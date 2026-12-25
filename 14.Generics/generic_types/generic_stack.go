package main
import "fmt"

// Create generic stack struct
type Stack[T any] struct{
	items []T
}

// Push element to the generic stack
func (s *Stack[T]) Push(item T) { // Using pointer receiver to change original items []T
	s.items = append(s.items, item)
}

// Pop element (the last element of the array) from the generic stack
func (s *Stack[T]) Pop() (T, bool) { // Using pointer receiver to change original items []T
	if len(s.items) == 0 {
		var zero T // default value (0, "", false, 0.0, nil) of generic type
		return  zero, false
	}
	lastIndex := len(s.items) - 1
	item := s.items[lastIndex]
	s.items = s.items[:lastIndex] // Go slicing expression: slice[start:end]
	return  item, true
}

func main() {
	// Create int stack using generic stack struct
	intStack := Stack[int]{}
	intStack.Push(100)
	intStack.Push(200)
	intStack.Push(300)

	var originalIntStack *Stack[int] = &intStack
	fmt.Println("Original intStack:", originalIntStack)

	val, _ := intStack.Pop()
	
	fmt.Println("New int slice:", intStack)
	fmt.Println("Popped the last element from intStack:", val)
	fmt.Println("\n")

	// Create string stack using generic stack struct
	stringStack := Stack[string]{}
	stringStack.Push("C/C++")
	stringStack.Push("Java")
	stringStack.Push("TypeScript")
	stringStack.Push("GoLang")
	stringStack.Push("Python")
	stringStack.Push("Assembly")

	var originalStringStack *Stack[string] = &stringStack
	fmt.Println("Original stringStack:", originalStringStack)

	strVal, _ := stringStack.Pop()

	fmt.Println("New string slice:", stringStack)
	fmt.Println("Popped the last element from stringStack:", strVal)
}