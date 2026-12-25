package user

import "errors"

type User struct {
	age    uint8
	active bool
	name   string
}

func NewUser(name string, age uint8) (*User, error) {

	if len(name) == 0 {
		return &User{}, errors.New("Имя не может быть пустой строкой")
	}

	if age > 120 {
		return &User{}, errors.New("возраст должен быть менее 120")

	}

	return &User{
		name:   name,
		age:    age,
		active: true,
	}, nil
}

func (u *User) Name() string {
	return u.name
}
