package nats

import (
	"math/rand"
	"time"
)

const (
	retryBaseDelay   = 5 * time.Second
	retryMaxDelay    = 5 * time.Minute
	retryMaxExponent = 6
)

func RetryDelay(delivered uint64) time.Duration {
	if delivered == 0 {
		delivered = 1
	}
	exponent := min(delivered-1, uint64(retryMaxExponent))
	delay := min(retryBaseDelay*time.Duration(1<<exponent), retryMaxDelay)
	jitterMax := min(delay/2, retryMaxDelay-delay)
	if jitterMax <= 0 {
		return delay
	}
	return delay + time.Duration(rand.Int63n(int64(jitterMax)+1))
}
