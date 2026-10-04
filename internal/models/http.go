package models

type FilterParams struct {
	FullName  string `json:"full_name"`
	GroupCode string `json:"group_code"`
	Type      string `json:"type"`
	Page      int    `json:"page"`
	Size      int    `json:"size"`
}

type HistoryParams struct {
	FullName  string `json:"full_name"`
	GroupCode string `json:"group_code"`
	Type      string `json:"type"`
	DateFrom  string `json:"date_from"`
	DateTo    string `json:"date_to"`
	Page      int    `json:"page"`
	Size      int    `json:"size"`
}
