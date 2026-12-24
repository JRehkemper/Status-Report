package runner

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/jrehkemper/status-report/station/internal/config"
	"github.com/jrehkemper/status-report/station/internal/domain"
)

type Runner struct {
	config *config.Config
}

func New(config *config.Config) *Runner {
	runner := &Runner{
		config: config,
	}
	return runner
}

func (r *Runner) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for idx, rule := range r.config.Rules {
		if ctx.Err() != nil {
			break
		}

		log.Printf("setup rule %d", idx)
		wg.Add(1)
		go r.setupCheck(ctx, rule, &wg)
	}

	<-ctx.Done()
	log.Println("stopping runner, waiting for checks.")
	wg.Wait()
}

func (r *Runner) setupCheck(ctx context.Context, rule domain.Rule, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(time.Duration(rule.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.Printf("Executing %s-Check on %s every %d seconds.", rule.Method, rule.TargetHost, rule.IntervalSeconds)
		}
	}
}
