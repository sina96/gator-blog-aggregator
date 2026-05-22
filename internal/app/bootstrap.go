package app

import (
	"database/sql"

	_ "github.com/lib/pq"
	"github.com/sina96/gator-blog-aggregator/internal/config"
	"github.com/sina96/gator-blog-aggregator/internal/database"
)

func Bootstrap() (*State, *sql.DB, error) {
	cfg, err := config.Read()
	if err != nil {
		return nil, nil, err
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		return nil, nil, err
	}

	return &State{
		DB:  database.New(db),
		Cfg: &cfg,
	}, db, nil
}
