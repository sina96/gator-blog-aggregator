package app

import (
	"github.com/sina96/gator-blog-aggregator/internal/config"
	"github.com/sina96/gator-blog-aggregator/internal/database"
)

type State struct {
	DB  *database.Queries
	Cfg *config.Config
}
