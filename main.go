package main

import (
	"fmt"
	"log"

	"github.com/johannarilo/blog-aggregator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf(" Following Error %v", err)
	}

	cfg.SetUser("Jovana")
	cfg, err = config.Read()
	if err != nil {
		log.Fatalf(" Following Error %v", err)
	}

	fmt.Println(cfg)
}
