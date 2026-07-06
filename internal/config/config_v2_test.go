package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestJWTConfigUnmarshalExpireHours(t *testing.T) {
	reader := strings.NewReader(`
jwt:
  secret: "go-mall-secret-key"
  expire_hours: 24
`)

	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(reader); err != nil {
		t.Fatalf("read config failed: %v", err)
	}

	var cfg ConfigV2
	if err := v.Unmarshal(&cfg); err != nil {
		t.Fatalf("unmarshal config failed: %v", err)
	}

	if cfg.JWT.ExpireHour != 24 {
		t.Fatalf("expire hour = %d, want 24", cfg.JWT.ExpireHour)
	}
}
