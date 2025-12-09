package model

import (
	"fx-example/internal/pkg/common"

	"github.com/google/uuid"
)

type User struct {
	common.SqlModel
	Name     string `json:"name" gorm:"column:name"`
	Email    string `json:"email" gorm:"column:email"`
	Password string `json:"-" gorm:"column:password"`
}

func (User) TableName() string {
	return "users"
}

func (u *User) GetUserId() uuid.UUID {
	return u.ID
}

func (u *User) GetEmail() string {
	return u.Email
}
