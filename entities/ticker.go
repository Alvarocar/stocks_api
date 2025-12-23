package entities

type Ticker struct {
	ID        int    `json:"id" gorm:"primaryKey"`
	Symbol    string `json:"symbol"`
	CompanyID int    `json:"company_id"`
}