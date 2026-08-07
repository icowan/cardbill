package database

import "embed"

//go:embed migrations/sqlite/*.sql migrations/postgres/*.sql migrations/postgres-vector/*.sql
var migrationFS embed.FS
