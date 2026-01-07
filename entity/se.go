package entity

import (
	"gorm.io/gorm"
)

type Se struct{
	gorm.Model
	Name	string	`valid:requied`
	GPA		float64
	StudentID string
	Email	string
}