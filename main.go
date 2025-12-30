package main

import (
	"Rentalmotor/Controller"
	"Rentalmotor/Model/Connection"

	"github.com/gin-gonic/gin"
)

func main() {
	port := ":1211"
	r := gin.Default()
	Connection.ConnectDatabase()

	// Middleware CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	})

	//###BEGIN WEB API
	// Get data
	r.GET("/api/RentalMotor/GetData", Controller.GetData)

	// Get all data
	r.GET("/api/RentalMotor/GetAllData", Controller.GetAllData)

	// Insert data
	r.POST("/api/RentalMotor/InsertData", Controller.InsertData)

	// Update data
	r.PUT("/api/RentalMotor/UpdateData", Controller.UpdateData)

	// Delete data
	r.DELETE("/api/RentalMotor/DeleteData", Controller.DeleteData)
	//###END WEB API

	r.Run(port)
}
