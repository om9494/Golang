package user

import (
	"errors"
	"fmt"
	"time"
)

type User struct {
	firstname string
	lastname  string
	birthdate string
	createdAt time.Time
}

// when a function is attached to or declared with struct then it is a method syntax
// here we declare an extra (u user) we declares it as method for the struct
func (u User) Output() {
	fmt.Println(u.firstname, u.lastname, u.birthdate, u.createdAt)
}

// whenever we use a (u user) then a copy is created not the actual value so if we want to edit the values then use pointer for the actual data
// like

func (u *User) ClearUserName() {
	u.firstname = ""
	u.lastname = ""
	u.birthdate = ""
}

// constructors are not available in golang but we can create a function which returns the struct value like below
func NewUser(firstname, lastname, birthdate string) (User, error) {
	// add validation for the input values if they are empty then return error
	if firstname == "" || lastname == "" || birthdate == "" {
		return User{}, errors.New("all fields are required")
	}
	return User{
		firstname: firstname,
		lastname:  lastname,
		birthdate: birthdate,
		createdAt: time.Now(),
	}, nil
}

// so instead of creating the struct value directly we can use the above function to create the struct value like below
