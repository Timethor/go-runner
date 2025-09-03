package uuid

import (
	"github.com/hashicorp/go-uuid"
	"strconv"
	"time"
)

func New() string {
	u, err := uuid.GenerateUUID()
	if err == nil {
		return u
	}
	return fallbackTimeBasedUUID()
}

func fallbackTimeBasedUUID() string {
	timeStr := strconv.FormatInt(time.Now().UnixNano(), 10) // Should always be 19 digits
	tb := []byte(timeStr)
	u, err := uuid.FormatUUID(tb[:16]) // Ensure we only take the first 16 bytes (most significant bits)
	if err == nil {
		return u
	}
	return timeStr
}
