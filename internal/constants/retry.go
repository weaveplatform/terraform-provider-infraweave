package constants

import "time"

// Post-write reads retry at a fixed interval within the caller deadline.
const (
	DefaultReadMaxRetries    = 30
	DefaultReadRetryInterval = 2 * time.Second
	DefaultReadRetryTimeout  = 90 * time.Second
	DefaultPollingInterval   = 3 * time.Second
)
