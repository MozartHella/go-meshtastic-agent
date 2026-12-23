package discord

import "time"

const (
	maxErrorsAllowed = 5
	retryDelay       = 2 * time.Second
	requestTimeout   = 10 * time.Second
)
