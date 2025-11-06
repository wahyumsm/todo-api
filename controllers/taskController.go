package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/username/todo-api/models"
	"gorm.io/gorm"
)

func CreateTask(c *gin.Context, db *gorm.DB) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	task.Status = "pending"
	db.Create(&task)
	c.JSON(http.StatusOK, task)
}

func GetTasks(c *gin.Context, db *gorm.DB) {
	var tasks []models.Task
	db.Find(&tasks)
	c.JSON(http.StatusOK, tasks)
}

func GetTask(c *gin.Context, db *gorm.DB) {
	id := c.Param("id")
	var task models.Task
	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	c.JSON(http.StatusOK, task)
}

func UpdateTask(c *gin.Context, db *gorm.DB) {
	id := c.Param("id")
	var task models.Task
	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Save(&task)
	c.JSON(http.StatusOK, task)
}

func DeleteTask(c *gin.Context, db *gorm.DB) {
	id := c.Param("id")
	db.Delete(&models.Task{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}

func MarkDone(c *gin.Context, db *gorm.DB) {
	id := c.Param("id")
	var task models.Task
	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	task.Status = "done"
	db.Save(&task)
	c.JSON(http.StatusOK, task)
}
