package main

import (
	"flag"
	"fmt"
	"log"
)

type config struct {
	port      int
	nameOfEnv string
}

type application struct {
	config config
	logger *log.Logger
}

func main() {
	var cfg config

	flag.IntVar(&cfg.port, "port", 8080, "API server port")
	flag.StringVar(&cfg.nameOfEnv, "env", "development", "Environment (development|staging|production)")
	flag.Parse()

	fmt.Printf("start %d", cfg.port)

}
