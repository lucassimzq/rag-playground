package profiles

import "encore.dev/storage/sqldb"

var db = sqldb.NewDatabase("profiles", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})
