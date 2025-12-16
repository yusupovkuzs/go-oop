package main

import (
	"fmt"
	"go-oop/structures"
)

func main() {
	user := structures.User{Username: "vlad", Password: "12345", Role: "admin"}

	fmt.Println(user.Authenticate("wrong")) // false
	fmt.Println(user.Authenticate("wrong")) // false
	fmt.Println(user.Authenticate("wrong")) // false → аккаунт блокируется

	fmt.Println(user.IsLocked)
	// true

	user.ResetPassword("newpass")
	fmt.Println(user.Authenticate("newpass"))
	// true

	fmt.Println(user.HasAccess("dashboard"))
	// true для admin

	otp := user.SendOTP()
	fmt.Println("Отправлен OTP:", otp)

}
