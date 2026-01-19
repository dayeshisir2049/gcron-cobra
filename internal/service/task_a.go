package service

import (
	"context"
	"log"
	"time"
)

type TaskAParams struct {
	DryRun bool
	Limit  int
}

func RunTaskA(ctx context.Context, params TaskAParams) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	select {
	case <-ctx.Done():
		log.Println("job timeout or canceled")
	case <-time.After(3 * time.Second):
		log.Printf("run TaskA, dryRun=%v, limit=%d", params.DryRun, params.Limit)
		log.Println("job done")
	}

	// 真实业务逻辑

	return nil
}
