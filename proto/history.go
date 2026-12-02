package proto

type HistoryList struct {
	ProjectID string `json:"projectId"`
	ProfileID string `json:"profileId"`
	Limit     int    `json:"limit,omitempty"`
	Query     string `json:"query,omitempty"`
	// Auto marks a listing nobody asked for: the project's recent list
	// refreshing itself. It is served from the cache while an agent of the
	// provider works in that folder, because for agy a fresh listing starts
	// an `agy acp` that would cancel the running turn
	// (providers.IdleOnlyProbe). A listing the user asked for is never held.
	Auto bool `json:"auto,omitempty"`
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
