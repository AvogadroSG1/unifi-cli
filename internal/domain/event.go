package domain

// Event represents a UniFi event log entry.
type Event struct {
	ID        string `json:"_id"                table:"id"`
	Timestamp int64  `json:"datetime"           table:"timestamp"`
	Message   string `json:"msg"                table:"message"`
	Type      string `json:"key"                table:"type"`
	Severity  string `json:"severity,omitempty" table:"severity"`
	Category  string `json:"category,omitempty" table:"category"`
}

// Alarm represents a UniFi alarm entry.
type Alarm struct {
	ID       string `json:"_id"      table:"id"`
	Severity string `json:"key"      table:"severity"`
	Message  string `json:"msg"      table:"message"`
	Archived bool   `json:"archived" table:"archived"`
}
