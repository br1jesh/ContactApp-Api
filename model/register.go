package model

import "github.com/jinzhu/gorm"

type Register struct {
	gorm.Model
	UserID   uint   `json:"user_id"`
	UserName string `json:"username"` 
	Password string `json:"password"`
	Email    string `json:"email"`
}
