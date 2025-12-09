package model

import "gorm.io/gorm"

type Vox struct {
	gorm.Model
	/*

		gorm.Model struct
		type Model struct {
		ID	uint `gorm:"primaryKey"`
		CreatedAt time.Time
		UpdatedAt time.Time
		DeletedAt gorm.DeletedAt `gorm:"index"`
		}


	*/
	Name    string `json:"name"`
	Surname string `json:"surname"`
}
