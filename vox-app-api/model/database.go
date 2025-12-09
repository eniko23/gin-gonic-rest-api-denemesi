package model

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Database() (*gorm.DB, error) {

	dns := "host=localhost user=postgres password=27632763 dbname=vox port=5432 sslmode=disable "
	db, err := gorm.Open(postgres.Open(dns), &gorm.Config{})

	if err != nil {

		log.Fatal(err.Error())

	}

	if err = db.AutoMigrate(&Vox{}); err != nil {
		log.Println(err)
	}

	return db, err

}
