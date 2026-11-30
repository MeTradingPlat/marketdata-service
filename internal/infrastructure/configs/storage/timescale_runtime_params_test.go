package storage

import (
	"testing"

	"github.com/MeTradingPlat/marketdata-service/internal/infrastructure/configs"
)

func integrationConfig() *configs.Config {
	return &configs.Config{DBHost: "127.0.0.1", DBPort: "5432", DBName: "marketdata", DBUser: "user", DBPassword: "secret"}
}

func TestConnectWithRuntimeParams(t *testing.T) {
	pool := connectWithRuntimeParams(integrationConfig(), 4, map[string]string{"statement_timeout": "0"})
	defer pool.Close()
	if pool.Config().MaxConns != 4 || pool.Config().ConnConfig.RuntimeParams["statement_timeout"] != "0" {
		t.Fatalf("runtime params not applied: %+v", pool.Config().ConnConfig.RuntimeParams)
	}
	plain := connectWithRuntimeParams(integrationConfig(), 3, nil)
	defer plain.Close()
	if _, ok := plain.Config().ConnConfig.RuntimeParams["statement_timeout"]; ok {
		t.Fatalf("statement_timeout must not be set without runtime parameters")
	}
}
