package RentalMotorModel

type RentalMotor struct {
	ID   string `gorm:"type:int(10);primary_key" json:"id" form:"id"`
	Stok int    `gorm:"type:int(115)" json:"stok" form:"stok"`
	Nama string `gorm:"type:varchar(100)" json:"nama" form:"nama"`
}
