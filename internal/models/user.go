package models

import "errors"

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

func (u User) ValidateForRegister() error {

	if u.Username == "" {
		return errors.New("Username is empty")
	}

	return nil
}
