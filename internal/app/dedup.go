package app

import (
	phLog "swapservice/internal/logger"
	"sync"
	"time"
)

// Deduplication maintain message and skip duplicate
type Deduplication struct {
	DeduplicationTTL time.Duration
	recentMessages   map[string]time.Time
	mux              sync.Mutex
	Log              phLog.Logger
}

func NewDeduplication(logger phLog.Logger, msgTTL time.Duration) *Deduplication {
	return &Deduplication{DeduplicationTTL: msgTTL, recentMessages: make(map[string]time.Time), Log: logger}
}

func (d *Deduplication) isDuplicateMessage(swapMsg string) bool {
	d.mux.Lock()
	defer d.mux.Unlock()

	msgStr := swapMsg
	_, seen := d.recentMessages[msgStr]
	if seen {
		d.Log.Infof("Duplicate for value %v, dedup TTL is %v", swapMsg, d.DeduplicationTTL)
		return true // Duplicate message
	}

	// Remember this message and remove it after the deduplication TTL
	d.recentMessages[msgStr] = time.Now()
	time.AfterFunc(d.DeduplicationTTL, func() {
		d.mux.Lock()
		defer d.mux.Unlock()
		delete(d.recentMessages, msgStr)
	})
	return false
}
