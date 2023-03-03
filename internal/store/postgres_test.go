package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMigrationsEmbedded(t *testing.T) {
	entries, err := migrationsFS.ReadDir("migrations")
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(entries), 2)

	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	assert.Contains(t, names, "001_create_orders.sql")
	assert.Contains(t, names, "002_create_settlements.sql")
}

func TestMigrationContent(t *testing.T) {
	data, err := migrationsFS.ReadFile("migrations/001_create_orders.sql")
	assert.NoError(t, err)
	assert.Contains(t, string(data), "CREATE TABLE IF NOT EXISTS orders")
}
