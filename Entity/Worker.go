package Entity

import "gorm.io/gorm"

type Worker struct {
	gorm.Model
	Name    string `json:"Name"`
	Surname string `json:"Surname"`
}
