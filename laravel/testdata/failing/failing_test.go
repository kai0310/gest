// Tests that fail on purpose. The tests of the package run them and check
// that the failures point at these lines.
package failing

import (
	"context"
	"testing"

	framework "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	. "github.com/kai0310/earwig"
	. "github.com/kai0310/earwig/laravel"
)

type Flight struct {
	ID   int64
	Name string
}

func (Flight) TableName() string { return "flights" }

var flights = factory.New(func(*factory.Faker) Flight { return Flight{Name: "LAX"} })

func init() {
	Uses(func(t *testing.T) *laraveltest.Client {
		options := framework.Options{
			Drivers: []db.Driver{sqlite.Driver},
			Config:  laraveltest.Config(),
			Migrations: []db.Migration{{Name: "2026_01_01_000000_create_flights_table", Run: func(ctx context.Context) error {
				return db.From(ctx).Schema().Create(ctx, "flights", func(table *db.Blueprint) {
					table.ID()
					table.String("name").Unique()
				})
			}}},
		}
		options.Config.Database.URL = "sqlite::memory:"

		return laraveltest.New(t, options, laraveltest.RefreshDatabase)
	})
}

func TestFailing(t *testing.T) {
	defer Suite(t)()

	It("counts", func() {
		AssertDatabaseCount("flights", 5) // LINE
	})

	It("creates the same name twice", func() {
		Create(flights)
		Create(flights) // LINE
	})

	It("finds nothing", func() {
		Find[Flight](42) // LINE
	})
}
