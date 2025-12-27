package dtos

type StockFilters struct {
	SearchText  *string `form:"search" json:"search,omitempty"`
	CompanyName *string `form:"company" json:"company,omitempty"`
	Symbol      *string `form:"symbol" json:"symbol,omitempty"`
	Action      *string `form:"action" json:"action,omitempty"`
	RatingFrom  *string `form:"rating_from" json:"rating_from,omitempty"`
	RatingTo    *string `form:"rating_to" json:"rating_to,omitempty"`
	Cursor      *int    `form:"cursor" json:"cursor,omitempty"` // last record ID
	Limit       int     `form:"limit" json:"limit"`
}

func (f *StockFilters) SetDefaults() {
	if f.Limit == 0 {
		f.Limit = 20
	}
	if f.Limit > 50 {
		f.Limit = 50
	}
}
