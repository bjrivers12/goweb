package main

import (
	"log"
	"time"
)


type User struct {
	FirstName string
	LastName string
	PhoneNumber string
	Age int
	Birthdate time.Time
}

var Special string

func main() {
	user := User {
		FirstName: "Trevor",
		LastName: "Rivers",
		PhoneNumber: "5555555",
	}

	log.Println(user.FirstName, user.Birthdate)
}




