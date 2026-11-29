package main
import (
	"encoding/json"
	"fmt"
)

type Student struct {
	// means change key named 'first_name' change from struct to JSON 
	FirstName string `json:"first_name"`

	// means change key named 'last_name' change from struct to JSON
	LastName string `json:"last_name"`

	// "omitempty" means if there is no value (zero value) omit that value in JSON
	Age int `json:"age,omitempty"`

	// "-" means don't include this field in JSON
	Password string `json:"-"`
}

func main() {
	s := Student{
		FirstName: "Shwe",
		LastName: "Htet",
		Password: "secret123",
	}

	// change from Struct to JSON (Marshaling)
	jsonData, _ := json.Marshal(s)
	fmt.Println(string(jsonData))
	// Output: {"first_name":"Shwe","last_name":"Htet"}
	// There is on age and password because age is zero and password is "-"
}