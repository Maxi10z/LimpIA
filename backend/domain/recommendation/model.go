package recommendation

// Kind classifies the type of storage recommendation.
type Kind string

const (
	KindInstaller    Kind = "installer"
	KindTemporary    Kind = "temporary"
	KindLargeVideo   Kind = "large_video"
	KindDuplicate    Kind = "duplicate"
	KindOldLargeFile Kind = "old_large_file"
	KindUnusedApp    Kind = "unused_app"
)

// RiskLevel communicates how safe it is to review/remove an item.
type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

// Item represents a single read-only recommendation presented to the user.
type Item struct {
	ID        string    `json:"id"`
	Kind      Kind      `json:"kind"`
	Title     string    `json:"title"`
	Path      string    `json:"path"`
	SizeBytes int64     `json:"sizeBytes"`
	Risk      RiskLevel `json:"risk"`
	Reason    string    `json:"reason"`
	Category  string    `json:"category"`
}
