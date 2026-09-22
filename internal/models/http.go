package models

type FilterParams struct {
	FullName  string `json:"full_name"`
	GroupCode string `json:"group_code"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	Page      int    `json:"page"`
	Size      int    `json:"size"`
}
