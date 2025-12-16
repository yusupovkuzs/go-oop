package structures

import (
	"errors"
	"math/rand"
	"strconv"
)

type User struct {
	Username            string
	Password            string
	Role                string // e.g., "admin", "user", "guest"
	FailedLoginAttempts int
	IsLocked            bool
}

func (u *User) Authenticate(password string) bool {
	if u.IsLocked {
		return false
	}
	if u.Password == password {
		u.FailedLoginAttempts = 0
		return true
	}
	u.FailedLoginAttempts++
	if u.FailedLoginAttempts >= 3 {
		u.IsLocked = true
	}
	return false
}

func (u *User) ChangePassword(oldPassword, newPassword string) error {
	if u.Password != oldPassword {
		return errors.New("старый пароль неверен")
	}
	u.Password = newPassword
	return nil
}

func (u *User) ResetPassword(newPassword string) {
	u.Password = newPassword
	u.FailedLoginAttempts = 0
	u.IsLocked = false
}

func (u User) HasAccess(resource string) bool {
	switch u.Role {
	case "admin":
		return true
	case "user":
		return resource != "admin_panel"
	case "guest":
		return resource == "public_page"
	default:
		return false
	}
}

func (u *User) SendOTP() string {
	min := 100000
	max := 999999
	return strconv.Itoa(rand.Intn(max-min+1)+min)
}
