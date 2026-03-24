package repository

import (
	"errors"
	"testing"

	"github.com/mbookeeping/journal_service/internal/config"
)

func TestShouldRetryWithoutPassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  *config.ClickHouseConfig
		err  error
		want bool
	}{
		{
			name: "retries for default user auth failure",
			cfg: &config.ClickHouseConfig{
				Username: "default",
				Password: "test",
			},
			err:  errors.New("clickhouse [handshake]:: 516 code: Authentication failed: password is incorrect, or there is no user with such name"),
			want: true,
		},
		{
			name: "does not retry for non default user",
			cfg: &config.ClickHouseConfig{
				Username: "service",
				Password: "test",
			},
			err:  errors.New("AUTHENTICATION_FAILED"),
			want: false,
		},
		{
			name: "does not retry when password already empty",
			cfg: &config.ClickHouseConfig{
				Username: "default",
				Password: "",
			},
			err:  errors.New("authentication failed"),
			want: false,
		},
		{
			name: "does not retry for non auth error",
			cfg: &config.ClickHouseConfig{
				Username: "default",
				Password: "test",
			},
			err:  errors.New("dial tcp 127.0.0.1:9000: connect: connection refused"),
			want: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := shouldRetryWithoutPassword(tt.cfg, tt.err); got != tt.want {
				t.Fatalf("shouldRetryWithoutPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}
