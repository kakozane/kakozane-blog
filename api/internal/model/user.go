package model

import "time"

type User struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	Role        string    `json:"role"`
	RoleID      int64     `json:"roleId"`
	RoleCode    string    `json:"roleCode"`
	RoleName    string    `json:"roleName"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type UserInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	RoleID      int64  `json:"roleId"`
}

type UserUpdate struct {
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	RoleID      int64  `json:"roleId"`
	Status      string `json:"status"`
}

// RegistrationInput is separate from administrator-created users.
type RegistrationInput struct {
	UserInput
	Email string `json:"email"`
	Code  string `json:"code"`
}

type EmailCodeInput struct {
	Email string `json:"email"`
}
