package entities

type Company struct {
	ID   int    `json:"id" gorm:"primaryKey"`
	Name string `json:"name"`
}