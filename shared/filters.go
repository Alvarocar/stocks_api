package shared

type TextFilter struct {
	Field string `json:"field"`
	Type  string `json:"type"`
}

type ListFilter[Option any] struct {
	Field   string   `json:"field"`
	Type    string   `json:"type"`
	Options []Option `json:"options"`
}
