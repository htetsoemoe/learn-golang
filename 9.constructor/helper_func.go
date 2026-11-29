package main
import "fmt"

type Person struct {
	Name string
	Age int
}

// Constructor function or Helper Function which starts with 'New' by convention
func NewPerson(name string, age int) *Person {
	// We can write default values in here.
	if age < 0 {
		age = 0
	}
	return  &Person{
		Name: name,
		Age: age,
	}
}

func main() {
	// Create a struct using with helper function
	p := NewPerson("John Doe", 25)
	fmt.Println(p)
}
