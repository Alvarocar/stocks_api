package dtos

import (
	"stocks_api/db"
	"stocks_api/shared"
)

type StockFiltersResponse struct {
	Symbol  shared.TextFilter                `json:"symbol"`
	Company shared.TextFilter                `json:"company"`
	Actions shared.ListFilter[db.ActionType] `json:"actions"`
	Ratings shared.ListFilter[db.RatingType] `json:"ratings"`
}

func NewStockFiltersResponse() *StockFiltersResponse {
	return &StockFiltersResponse{
		Symbol: shared.TextFilter{
			Field: "symbol",
			Type:  "text",
		},
		Company: shared.TextFilter{
			Field: "company_name",
			Type:  "text",
		},
		Actions: shared.ListFilter[db.ActionType]{
			Field:   "action",
			Type:    "list",
			Options: shared.AllActions[:],
		},
		Ratings: shared.ListFilter[db.RatingType]{
			Field:   "rating",
			Type:    "list",
			Options: shared.AllRatings[:],
		},
	}
}
