package main

import (
	"fmt"
)

type User struct {
	Name string
	Age  int
}
func customUser(usr User) {
	fmt.Println("User:", usr.Name, "is", usr.Age, "days old");

}
func (u User) printUser() {
	 fmt.Sprintf("User: %s is %d days old", u.Name, u.Age)
}

func main() {
	var u1 User;
	u1 = User {
		Name: "Mehemed",
		Age : 17,
	}
	// fmt.Println("User 1:", u1.Name, "is", u1.Age, "days old");
	//customUser(u1);
	(u1).printUser();
	u2 := User{
		Name: "Ali",
		Age:  10,
	}
	u2.printUser();
	//customUser(u2);
}