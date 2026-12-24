package main

import (
	"context"
	"log"

	"github.com/jrehkemper/status-report/station/internal/config"
	"github.com/jrehkemper/status-report/station/internal/runner"
)

func main() {
	log.Printf("starting status report")

	ctx := context.Background()

	config := config.New()

	runner := runner.New(config)
	runner.Run(ctx)

}
