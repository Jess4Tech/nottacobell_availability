package repository

import (
	"database/sql"

	"go.uber.org/fx"
)

func NewRepository(db *sql.DB) *Queries {
	return New(db)
}

var Module = fx.Module("Repository",
	fx.Provide(NewRepository),
)
