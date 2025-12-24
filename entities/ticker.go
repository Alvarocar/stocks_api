package entities

type Ticker struct {
	ID        int    `json:"id"`
	Symbol    string `json:"symbol"`
	CompanyID int    `json:"company_id"`
}
