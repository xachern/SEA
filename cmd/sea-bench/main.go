package main

import (
	"context"
	"fmt"
	"log"

	"myeth/internal/benchmark"
	"myeth/internal/config"
)

func main() {
	_, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	runner := benchmark.NewRunner()
	if err = runner.RunAll(context.Background()); err != nil {
		log.Fatalf("run benchmark: %v", err)
	}

	fmt.Println("sea-bench scaffold executed")
}
