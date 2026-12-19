package services

import "github.com/htetsoemoe/go-api/models"

func GetUsers() []models.User {
	return  []models.User{
		{
			ID: 1,
			Name: "John",
			Email: "john@example.com",
		},
		{
			ID: 2,
			Name: "David",
			Email: "david@example.com",
		},
	}
}