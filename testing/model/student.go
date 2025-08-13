package model

type Student struct{
	RollNo int `json:"roll_no" validate:"required,min=1"`
	Marks int `json:"marks" validate:"required,gte=1,lte=10"`
	Name string `json:"name" validate:"required,min=2,max=100"`
}