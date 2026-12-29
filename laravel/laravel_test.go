package laravel_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	framework "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	. "github.com/kai0310/earwig"
	. "github.com/kai0310/earwig/laravel"
)

type Member struct {
	ID   int64
	Name string
}

func (m Member) AuthIdentifier() string  { return strconv.FormatInt(m.ID, 10) }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

type Flight struct {
	ID     int64
	Name   string
	Status *string
}

func (Flight) TableName() string { return "flights" }

var flights = factory.New(func(fake *factory.Faker) Flight {
	return Flight{Name: fake.Unique().Word()}
})

func delayed(f *Flight) { f.Status = new("delayed") }

// A real application passes bootstrap.Options() instead.
func init() {
	Uses(func(t *testing.T) *laraveltest.Client {
		options := framework.Options{
			Drivers: []db.Driver{sqlite.Driver},
			Config:  laraveltest.Config(),
			Migrations: []db.Migration{{Name: "2026_01_01_000000_create_flights_table", Run: func(ctx context.Context) error {
				return db.From(ctx).Schema().Create(ctx, "flights", func(table *db.Blueprint) {
					table.ID()
					table.String("name").Unique()
					table.String("status").Nullable()
				})
			}}},
			Routes: framework.Routes{Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/today", func(r *web.Request) *web.Response {
					return web.JSON(map[string]string{"date": date.Today(r).String()})
				})
				route.Get("/me", func(r *web.Request) *web.Response {
					name := "guest"
					if member := auth.User[Member](r); member != nil {
						name = member.Name
					}

					return web.Text(name + " " + r.Header.Get("X-Team") + " " + r.BearerToken())
				}).Middleware(auth.Session[Member]{})
				route.Post("/flights", func(r *web.Request) *web.Response {
					var body struct {
						Name string `json:"name"`
					}
					if err := r.BindInto(&body); err != nil {
						return web.Fail(err)
					}
					if err := db.Table("flights").Insert(r.Context(), db.Values{"name": body.Name, "status": nil}); err != nil {
						return web.Fail(err)
					}

					return web.NoContent()
				})
			}},
		}
		options.Config.Database.URL = "sqlite::memory:"

		return laraveltest.New(t, options, laraveltest.RefreshDatabase)
	})
}

func TestRequests(t *testing.T) {
	defer Suite(t)()

	Describe("on a fixed day", func() {
		BeforeEach(func() {
			TravelTo(time.Date(2030, time.March, 4, 12, 0, 0, 0, time.Local))
		})

		It("returns the date", func() {
			res := GetJSON("/today").AssertOK().AssertJSONPath("date", "2030-03-04")

			Expect(res.Header.Get("Content-Type")).ToStartWith("application/json")
		})

		It("moves on with the clock", func() {
			Travel(24 * time.Hour)

			Get("/today").AssertJSONPath("date", "2030-03-05")
		})
	})

	It("acts as a user for the rest of the test", func() {
		Get("/me").AssertSee("guest")

		ActingAs(&Member{ID: 1, Name: "Hanako"})
		WithHeader("X-Team", "night")
		WithToken("secret")

		Get("/me").AssertSee("Hanako night secret")
	})

	It("starts the next test as a guest again", func() {
		Get("/me").AssertSee("guest").AssertDontSee("night")
	})

	It("answers 404 for unknown pages", func(path string) {
		Get(path).AssertNotFound()
	}).With("/missing", "/today/1").Parallel()
}

func TestDatabase(t *testing.T) {
	defer Suite(t)()

	// The application is still open when AfterEach runs.
	AfterEach(func() {
		AssertDatabaseMissing("flights", db.Values{"name": "never booked"})
	})

	It("creates models with a factory", func() {
		flight := Create(flights, delayed)

		Expect(flight.ID).Not.ToBe(0)
		AssertDatabaseHas("flights", db.Values{"id": flight.ID, "status": "delayed"})
		AssertModelExists(&flight)
		AssertDatabaseCount("flights", 1)

		found := Find[Flight](flight.ID)
		Expect(found.Name).ToBe(flight.Name)
		Refresh(&found)
		Expect(found.Status).Not.ToBeNil()
	})

	It("rolls back what the test before it wrote", func() {
		AssertDatabaseEmpty("flights")

		Expect(CreateMany(3, flights)).ToHaveCount(3)
		Expect(Make(flights).ID).ToBe(0)
		AssertDatabaseCount("flights", 3)
	})

	It("sees what a request writes", func() {
		PostJSON("/flights", map[string]string{"name": "LAX"}).AssertNoContent()

		AssertDatabaseHas("flights", db.Values{"name": "LAX"})
		AssertDatabaseMissing("flights", db.Values{"name": "JFK"})
	})

	It("keeps parallel tests apart", func(name string) {
		PostJSON("/flights", map[string]string{"name": name}).AssertNoContent()

		AssertDatabaseCount("flights", 1)
	}).With("NRT", "HND", "KIX").Parallel()
}
