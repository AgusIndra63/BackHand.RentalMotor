package RentalmotorRepository

import (
	"Rentalmotor/Model"
	"Rentalmotor/Model/Connection"
	"Rentalmotor/Model/RentalMotorModel"
)

func InsertRentalMotor(rentalmotor RentalMotorModel.RentalMotor) Model.BaseResponseModel {
	var result Model.BaseResponseModel
	db := Connection.DB

	query := "INSERT INTO tblreservasionline (id, stok, nama) VALUES (?, ?, ?)"
	tempResult := db.Exec(query, rentalmotor.ID, rentalmotor.Stok, rentalmotor.Nama)

	if tempResult.Error != nil {
		result = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Error",
			Message:       tempResult.Error.Error(),
			Data:          nil,
		}
	} else {
		result = Model.BaseResponseModel{
			CodeResponse:  200,
			HeaderMessage: "Success",
			Message:       "Data berhasil ditambahkan.",
			Data:          rentalmotor,
		}
	}

	return result
}

func UpdateRentalMotor(rentalmotor RentalMotorModel.RentalMotor) Model.BaseResponseModel {
	var result Model.BaseResponseModel
	db := Connection.DB

	query := "UPDATE tblreservasionline SET stok = ?, nama = ? WHERE id = ?"
	tempResult := db.Exec(query, rentalmotor.Stok, rentalmotor.Nama, rentalmotor.ID)

	if tempResult.Error != nil {
		result = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Error",
			Message:       tempResult.Error.Error(),
			Data:          nil,
		}
	} else {
		rowsAffected := tempResult.RowsAffected
		if rowsAffected == 0 {
			result = Model.BaseResponseModel{
				CodeResponse:  404,
				HeaderMessage: "Not Found",
				Message:       "Data dengan ID tersebut tidak ditemukan.",
				Data:          nil,
			}
		} else {
			result = Model.BaseResponseModel{
				CodeResponse:  200,
				HeaderMessage: "Success",
				Message:       "Data berhasil diubah.",
				Data:          nil,
			}
		}
	}

	return result
}

func DeleteRentalMotor(request RentalMotorModel.RentalMotor) Model.BaseResponseModel {
	var result Model.BaseResponseModel
	db := Connection.DB

	query := "DELETE FROM tblreservasionline WHERE id = ?"
	tempResult := db.Exec(query, request.ID)

	if tempResult.Error != nil {
		result = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Error",
			Message:       tempResult.Error.Error(),
			Data:          nil,
		}
	} else {
		rowsAffected := tempResult.RowsAffected
		if rowsAffected == 0 {
			result = Model.BaseResponseModel{
				CodeResponse:  404,
				HeaderMessage: "Not Found",
				Message:       "Data dengan ID tersebut tidak ditemukan.",
				Data:          nil,
			}
		} else {
			result = Model.BaseResponseModel{
				CodeResponse:  200,
				HeaderMessage: "Success",
				Message:       "Data berhasil dihapus.",
				Data:          nil,
			}
		}
	}

	return result
}

func GetRentalMotorByID(request RentalMotorModel.RentalMotor) Model.BaseResponseModel {
	var result Model.BaseResponseModel
	var rentalmotorlist []RentalMotorModel.RentalMotor
	db := Connection.DB

	query := "SELECT * FROM tblreservasionline"
	if request.ID != "" {
		query += " WHERE id = ?"
	}

	tempResult := db.Raw(query, request.ID).Find(&rentalmotorlist)

	if tempResult.Error != nil {
		result = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Error",
			Message:       tempResult.Error.Error(),
			Data:          nil,
		}
	} else {
		result = Model.BaseResponseModel{
			CodeResponse:  200,
			HeaderMessage: "Success",
			Message:       "Data retrieved successfully",
			Data:          rentalmotorlist,
		}
	}

	return result
}

func GetAllRentalMotor() Model.BaseResponseModel {
	var result Model.BaseResponseModel
	var rentalmotorlist []RentalMotorModel.RentalMotor
	db := Connection.DB

	query := "SELECT * FROM tblreservasionline"

	tempResult := db.Raw(query).Find(&rentalmotorlist)

	if tempResult.Error != nil {
		result = Model.BaseResponseModel{
			CodeResponse:  400,
			HeaderMessage: "Error",
			Message:       tempResult.Error.Error(),
			Data:          nil,
		}
	} else {
		result = Model.BaseResponseModel{
			CodeResponse:  200,
			HeaderMessage: "Success",
			Message:       "Data retrieved successfully",
			Data:          rentalmotorlist,
		}
	}

	return result
}
