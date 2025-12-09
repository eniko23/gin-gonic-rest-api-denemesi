package voxapp

import (
	"log"
	"net/http"
	"vox-app-api/vox-app-api/model"

	"github.com/gin-gonic/gin"
)

type NewVox struct {
	Name    string `json:"name" `
	Surname string `json:"surname"`
}

type VoxUpdate struct {
	Name    string `json:"name"`
	Surname string `json:"surname"`
}

func GetVoxs(c *gin.Context) {

	var voxs []model.Vox

	db, err := model.Database()
	if err != nil {
		log.Println(err)
	}

	if err := db.Find(&voxs).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, voxs)

}

func UpdateVox(c *gin.Context) {

	var vox model.Vox

	db, err := model.Database()

	if err != nil {
		log.Println(err)
	}

	if err := db.Where("id = ?", c.Param("id")).First(&vox).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vox bulunamadı "})
		return
	}
	var updateVox VoxUpdate

	if err := c.ShouldBindJSON(&updateVox); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.Model(&vox).Updates(model.Vox{Name: updateVox.Name, Surname: updateVox.Surname}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, vox)

}
func PostVox(c *gin.Context) {

	var vox NewVox

	if err := c.ShouldBindJSON(&vox); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newVox := model.Vox{Name: vox.Name, Surname: vox.Name}

	db, err := model.Database()
	if err != nil {
		log.Println(err)
	}

	if err := db.Create(&newVox).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return

	}

	c.JSON(http.StatusOK, newVox)

}

func GetVox(c *gin.Context) {

	var vox model.Vox

	db, err := model.Database()

	if err != nil {
		log.Println(err)

	}

	if err := db.Where("id=?", c.Param("1")).First(&vox).Error; err != nil {

		c.JSON(http.StatusNotFound, gin.H{"error": "vox kullanıcısı bulunamadı"})
		return

	}

	c.JSON(http.StatusOK, vox)

}

func DeleteVox(c *gin.Context) {

	var vox model.Vox

	db, err := model.Database()

	if err != nil {
		log.Println(err)
	}

	if err := db.Where("id = ?", c.Param("id")).First(&vox).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vox bulunamadı"})
		return
	}

	if err := db.Delete(&vox).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{" message": "vox silindi"})

}
