package services

import "fmt"

func Login(username string) bool {
	fmt.Println("Authenticating user:", username)
	fmt.Println("Login successful (simulation)")
	return true
}
