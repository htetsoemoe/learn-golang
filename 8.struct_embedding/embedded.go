package main
import "fmt"

type ContactInfo struct {
	Email string
	Phone string
}

type Person struct {
	FirstName string
	LastName string
}

type Employee struct {
	Position string
	Person // Embedding Person struct in Employee struct
	ContactInfo // Embedding ContactInfo struct in Employee struct
}

func main() {
	emp := Employee{
		Position: "Software Engineer",
		Person: Person{
			FirstName: "Soe",
			LastName: "Moe",
		},
		ContactInfo: ContactInfo{
			Email: "soemoe@email.com",
			Phone: "09123456789",
		},
	}

	fmt.Println("Employee's First Name:", emp.FirstName)
	fmt.Println("Employee's Email", emp.Email)
	fmt.Println("Full Info", emp)
}