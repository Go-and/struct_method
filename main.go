package main

import "fmt"

type User struct {

	name string
	age int64
	password string
}

func (u *User) setName(name1 string) {
	u.name = name1
}

func main() {
	user := User{"John", 17, "pass"}
	user.setName("Kolya")
	fmt.Println(user)
}