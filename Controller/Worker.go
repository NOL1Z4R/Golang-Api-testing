package Controller

import (
	"ApiTest/Common"
	"ApiTest/DTOs"
	"ApiTest/Entity"
	"github.com/gin-gonic/gin"
	"net/http"
)

func _mapToWorker(dto DTOs.CreateWorkerDTO) Entity.Worker {
	return Entity.Worker{
		Name:    dto.Name,
		Surname: dto.Surname,
	}
}

func CreateWorker(c *gin.Context) {

	var WorkerDto DTOs.CreateWorkerDTO

	if err := c.ShouldBindJSON(&WorkerDto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	Worker := _mapToWorker(WorkerDto)

	result := Common.DB.Create(&Worker)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"Worker cannot be created.": result.Error.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{"message": "The user has been created successfully", "Entity": Worker})
}

func GetAllWorkers(c *gin.Context) {

	workers := []Entity.Worker{}
	result := Common.DB.Find(&workers)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"There has been error during fetching the workers.": result.Error.Error(),
		})
	}

	c.JSON(http.StatusOK, gin.H{"workers": workers})
}

func GetWorkerById(c *gin.Context) {
	var worker Entity.Worker

	id := c.Param("id")

	result := Common.DB.First(&worker, id)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": result.Error.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"worker": worker})
}

func UpdateWorker(c *gin.Context) {

	var worker Entity.Worker
	id := c.Param("id")

	if err := Common.DB.First(&worker, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var updateWorkerDto DTOs.CreateWorkerDTO
	if err := c.ShouldBindJSON(&updateWorkerDto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := Common.DB.Model(&worker).Updates(updateWorkerDto)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": result.Error.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"message": "The user has been updated successfully", "Entity": worker})
}
