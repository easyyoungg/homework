package api

import (
	"errors"
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"
)

type MockAPIClient struct {
	requestCount int32
	rateLimiter  *time.Ticker
}

func NewMockAPIClient(rateLimitInterval time.Duration) *MockAPIClient {
	return &MockAPIClient{
		rateLimiter: time.NewTicker(rateLimitInterval),
	}
}

func (c *MockAPIClient) BackupCreative(adID string) (string, error) {
	<-c.rateLimiter.C
	time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)

	if rand.Float32() < 0.15 {
		return "", errors.New("backup_failed")
	}

	return fmt.Sprintf("creative_orig_%s", adID[3:]), nil
}

func (c *MockAPIClient) UpdateCreative(adID, creativeID string) error {
	<-c.rateLimiter.C
	count := atomic.AddInt32(&c.requestCount, 1)
	delay := time.Duration(50+rand.Intn(450)) * time.Millisecond
	time.Sleep(delay)

	if count%10 == 0 {
		return errors.New("rate_limit_exceeded")
	}

	if rand.Float32() < 0.15 {
		return errors.New("network_error")
	}

	return nil
}

func (c *MockAPIClient) RollbackCreative(adID, creativeID string) error {
	<-c.rateLimiter.C
	delay := time.Duration(50+rand.Intn(450)) * time.Millisecond
	time.Sleep(delay)

	if rand.Float32() < 0.1 {
		return errors.New("rollback_failed")
	}

	return nil
}
