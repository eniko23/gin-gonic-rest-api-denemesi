package main

import (
	"log"
	"vox-app-api/vox-app-api/model"
	"vox-app-api/vox-app-api/voxapp"

	"github.com/gin-gonic/gin"
)

func main() {

	db, err := model.Database()

	if err != nil {
		log.Println(err)
	}
	db.DB()

	router := gin.Default()

	router.GET("/voxs", voxapp.GetVoxs)
	router.GET("/vox", voxapp.GetVox)
	router.POST("/postvox", voxapp.PostVox)
	router.DELETE("/voxdelete", voxapp.DeleteVox)

	log.Fatal(router.Run(": 8080"))

}
