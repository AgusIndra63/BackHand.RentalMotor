package Controller

import (
	"Rentalmotor/Model"
	"Rentalmotor/Model/RentalMotorModel"
	RentalMotorRepository "Rentalmotor/Repository/RentalmotorRepository"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetData(c *gin.Context) {
	var request RentalMotorModel.RentalMotor
	response := RentalMotorRepository.GetRentalMotorByID(request)
	if response.CodeResponse != 200 {
		c.JSON(response.CodeResponse, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

func GetAllData(c *gin.Context) {
	response := RentalMotorRepository.GetAllRentalMotor()
	if response.CodeResponse != 200 {
		c.JSON(response.CodeResponse, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

func InsertData(c *gin.Context) {
	var request RentalMotorModel.RentalMotor
	var response Model.BaseResponseModel

	if err := c.ShouldBindJSON(&request); err != nil {
		response = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Bad Request",
			Message:       err.Error(),
			Data:          nil,
		}
		c.JSON(http.StatusBadRequest, response)
		return
	}

	response = RentalMotorRepository.InsertRentalMotor(request)
	if response.CodeResponse != 200 {
		c.JSON(response.CodeResponse, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

func UpdateData(c *gin.Context) {
	var request RentalMotorModel.RentalMotor
	var response Model.BaseResponseModel

	if err := c.ShouldBindJSON(&request); err != nil {
		response = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Bad Request",
			Message:       err.Error(),
			Data:          nil,
		}
		c.JSON(http.StatusBadRequest, response)
		return
	}

	response = RentalMotorRepository.UpdateRentalMotor(request)
	if response.CodeResponse != 200 {
		c.JSON(response.CodeResponse, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

func DeleteData(c *gin.Context) {
	var request RentalMotorModel.RentalMotor
	var response Model.BaseResponseModel

	if err := c.ShouldBindJSON(&request); err != nil {
		response = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Bad Request",
			Message:       err.Error(),
			Data:          nil,
		}
		c.JSON(http.StatusBadRequest, response)
		return
	}

	response = RentalMotorRepository.DeleteRentalMotor(request)
	if response.CodeResponse != 200 {
		c.JSON(response.CodeResponse, response)
		return
	}

	c.JSON(http.StatusOK, response)
}
