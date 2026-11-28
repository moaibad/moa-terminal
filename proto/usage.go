package proto

// UsageWindow is one limit bucket (e.g. claude "5 hours", agy "Gemini weekly").
type UsageWindow struct {
	Group    string  `json:"group"`
	Name     string  `json:"name"`
	Pct      float64 `json:"pct"`
	Kind     string  `json:"kind"` // "used" | "remaining"
	ResetsAt string  `json:"resetsAt,omitempty"`
	Disabled bool    `json:"disabled,omitempty"`
}

type ProfileUsage struct {
	ProfileID string        `json:"profileId"`
	Windows   []UsageWindow `json:"windows"`
	UpdatedAt string        `json:"updatedAt"`
	Error     string        `json:"error,omitempty"`
}

type UsageRefresh struct {
	ProfileID string `json:"profileId"`
}
