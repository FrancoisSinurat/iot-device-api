package response

import "iot-device-api/internal/domain"

type Login struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

func NewLogin(token string, user domain.User) Login {
	return Login{
		Token: token,
		User:  NewUser(user),
	}
}
