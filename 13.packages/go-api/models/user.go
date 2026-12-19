package models

type User struct {
	ID int `json:"id"` // Struct_tags
	Name string `json:"name"`
	Email string `json:"email"`
}
