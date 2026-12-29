package main

import (
	"fmt"

	"example.com/structs/user"
)

func main() {
	userfirstName := getUserData("Please enter your first name: ")
	userlastName := getUserData("Please enter your last name: ")
	userbirthdate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	// ... do something awesome with that gathered data!
	appUser, err := user.NewUser(userfirstName, userlastName, userbirthdate)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// you can also pass the pointer to the function like pass the address
	//e.g outputuserDetails(&appUser) look further function commanetd for the same
	outputuserDetails(appUser)
	//fmt.Println(appUser)
	appUser.ClearUserName()
	outputuserDetails(appUser)

}

func outputuserDetails(u user.User) {
	// if a pointer is passed then, function would look like this
	// func outputuserDetails(u *user){
	// you should not use u directly instead deference it and then use it like,
	// (*u).firstname still you can use u becoz go allows to use it but it refer to the address not the value
	// fmt.Println(u.firstname, u.lastname, u.birthdate)
	// }
	u.Output()
}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scan(&value)
	return value
}
