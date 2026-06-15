package forge

type Dependency struct {
	Name        string
	Path        string
	Description string
}

type Category struct {
	Title        string
	IsMulti      bool
	Dependencies []Dependency
}

var Catalog = []Category{
	{
		Title:   "What framework do you want to use in your Go project?",
		IsMulti: false,
		Dependencies: []Dependency{
			{
				Name:        "Standard-library",
				Path:        "",
				Description: "The built-in Go standard library HTTP package",
			},
			{
				Name:        "Chi",
				Path:        "github.com/go-chi/chi/v5",
				Description: "A lightweight, idiomatic and composable router for building Go HTTP services",
			},
			{
				Name:        "Gin",
				Path:        "github.com/gin-gonic/gin",
				Description: "Features a martini-like API with performance that is up to 40 times faster",
			},
			{
				Name:        "Fiber",
				Path:        "github.com/gofiber/fiber/v2",
				Description: "An Express inspired web framework built on top of Fasthttp",
			},
			{
				Name:        "Echo",
				Path:        "github.com/labstack/echo/v4",
				Description: "High performance, extensible, minimalist Go web framework",
			},
		},
	},
	{
		Title:   "What database driver do you want to use in your Go project?",
		IsMulti: false,
		Dependencies: []Dependency{
			{
				Name:        "None",
				Path:        "",
				Description: "Choose this option if you don't wish to install a specific database driver.",
			},
			{
				Name:        "Postgres (pgx)",
				Path:        "github.com/jackc/pgx/v5",
				Description: "Go postgres driver for Go's database/sql package",
			},
			{
				Name:        "Mysql",
				Path:        "github.com/go-sql-driver/mysql",
				Description: "MySQL-Driver for Go's database/sql package",
			},
			{
				Name:        "Sqlite",
				Path:        "github.com/mattn/go-sqlite3",
				Description: "sqlite3 driver conforming to the built-in database/sql interface",
			},
			{
				Name:        "Redis",
				Path:        "github.com/redis/go-redis/v9",
				Description: "Redis driver for Go.",
			},
			{
				Name:        "Mongo",
				Path:        "go.mongodb.org/mongo-driver",
				Description: "The MongoDB supported driver for Go.",
			},
		},
	},
	{
		Title:   "Tools",
		IsMulti: true,
		Dependencies: []Dependency{
			{
				Name:        "sqlc",
				Path:        "github.com/sqlc-dev/sqlc/cmd/sqlc",
				Description: "Generate type-safe code from SQL.",
			},
			{
				Name:        "goose",
				Path:        "github.com/pressly/goose/v3/cmd/goose",
				Description: "Database migrations tool.",
			},
			{
				Name:        "golang-migrate",
				Path:        "github.com/golang-migrate/migrate/v4",
				Description: "Database migrations for Go.",
			},
		},
	},
}
