package proto

type HistoryList struct {
	ProjectID string `json:"projectId"`
	ProfileID string `json:"profileId"`
	Limit     int    `json:"limit,omitempty"`
	Query     string `json:"query,omitempty"`
}

type HistoryDelete struct {
	ProjectID string `json:"projectId"`
	ProfileID string `json:"profileId"`
	ID        string `json:"id"`
}

type HistoryRename struct {
	ProjectID string `json:"projectId"`
	ProfileID string `json:"profileId"`
	ID        string `json:"id"`
	Title     string `json:"title"`
}

type HistoryEntry struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updatedAt"` // RFC3339
}
