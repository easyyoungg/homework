package api

import (
	"math/rand"
	"testing"
	"time"
)

// internal/api/mock_api_test.go
func TestMockAPIClient_UpdateCreative(t *testing.T) {
	client := NewMockAPIClient(10 * time.Millisecond)

	tests := []struct {
		name    string
		seed    int64
		wantErr bool
	}{
		{"成功案例", 1, false},
		{"网络错误", 2, true},
		{"速率限制", 10, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rand.Seed(tt.seed)
			err := client.UpdateCreative("ad_test", "creative_test")
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateCreative() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
