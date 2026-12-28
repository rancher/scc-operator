package controllers

import (
	"time"

	"github.com/rancher/scc-operator/internal/initializer"
)

func minResyncInterval() time.Time {
	now := time.Now()
	if initializer.DevMode.Get() {
		return now.Add(-devMinCheckin)
	}
	return now.Add(-prodMinCheckin)
}

// minBackfillRetryInterval returns the cutoff before which a registration missing ProductVersion
// may bypass the keepalive throttle again.
func minBackfillRetryInterval() time.Time {
	now := time.Now()
	if initializer.DevMode.Get() {
		return now.Add(-devBackfillRetry)
	}
	return now.Add(-prodBackfillRetry)
}
