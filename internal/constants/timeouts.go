package constants

import "time"

// Default time budgets cover construction, REST calls and subsequent reads or polling.
const (
	DefaultCreateTimeout      = 3 * time.Minute
	DefaultReadTimeout        = 3 * time.Minute
	DefaultUpdateTimeout      = 3 * time.Minute
	DefaultDeleteTimeout      = 3 * time.Minute
	DefaultRunTimeout         = time.Hour
	DefaultStackDeleteTimeout = 30 * time.Minute
)
