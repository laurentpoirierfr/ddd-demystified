// Package testenv démarre PostgreSQL avec Testcontainers, un conteneur
// pour le paquet de tests, et une base neuve par appel.
package testenv

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	once   sync.Once
	admin  string
	errPG  error
	serie  atomic.Int64
	actif  testcontainers.Container
	verrou sync.Mutex
)

// Main lance les tests, puis arrête le conteneur.
func Main(m *testing.M) {
	code := m.Run()
	verrou.Lock()
	if actif != nil {
		_ = testcontainers.TerminateContainer(actif)
	}
	verrou.Unlock()
	os.Exit(code)
}

// PostgresURL crée une base vide et rend son URL.
func PostgresURL(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("test d'intégration : démarre un conteneur")
	}
	once.Do(func() {
		ctx := context.Background()
		c, err := tcpostgres.Run(ctx, "docker.io/postgres:17-alpine",
			tcpostgres.WithDatabase("postgres"), tcpostgres.WithUsername("postgres"), tcpostgres.WithPassword("postgres"),
			tcpostgres.BasicWaitStrategies())
		if err != nil {
			errPG = err
			return
		}
		verrou.Lock()
		actif = c
		verrou.Unlock()
		admin, errPG = c.ConnectionString(ctx, "sslmode=disable")
	})
	if errPG != nil {
		t.Fatal(errPG)
	}
	nom := fmt.Sprintf("essai_%d", serie.Add(1))
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+nom); err != nil {
		t.Fatal(err)
	}
	return strings.Replace(admin, "/postgres?", "/"+nom+"?", 1)
}
