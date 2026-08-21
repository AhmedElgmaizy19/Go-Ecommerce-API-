package main

import (
	
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/config"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/database"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/logger"
)

func main() {
	log :=  logger.New()

	cfg ,err := config.Load()

	if err!= nil {
		log.Fatal().Err(err).Msg("failed to load config")

	}

	db, err :=  database.New(cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}

	mainDB, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to get database connection")
	}
	defer mainDB.Close()

}
