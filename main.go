package main

import (
	"github.com/ayushsarode/go-tasks-api/internal"
	"log"


	"github.com/gin-gonic/gin"
)

func main() {
	internal.InitRedis()
	r := gin.Default()
	r.Use(internal.RateLimiter())

	r.GET("/tasks", internal.GetTasks)
	r.POST("/addtask", internal.CreateTask)
	r.DELETE("/tasks/:id", internal.DeleteTask)

	log.Println("Tasks API running on :8080")

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}

}