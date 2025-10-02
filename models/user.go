package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Employee_id int    `json:"employee_id"`
	Name        string `json:"name"`
	Lastname    string `json:"lastname"`
	Birthday    string `json:"birthday"`
	Age         int    `json:"age"`
	Email       string `json:"email"`
	Tel         string `json:"tel"`
}

type UserRes struct {
	Employee_id int    `json:"employee_id"`
	Name        string    `json:"name"`
	Lastname    string    `json:"lastname"`
	Age         int    `json:"age"`
	Generation  string `json:"generation"`
}
