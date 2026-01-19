package cmd

import (
	"context"
	"gcron-cobra/internal/config"
	"log"
	"os"
	"time"

	"github.com/go-co-op/gocron"
	"gopkg.in/yaml.v3"
)

type Scheduler struct {
	s *gocron.Scheduler
}

func New() *Scheduler {
	return &Scheduler{
		s: gocron.NewScheduler(time.Local),
	}
}

func (sc *Scheduler) Start(ctx context.Context) {
	cfg, err := LoadConfig("./internal/config/config.yaml")
	if err != nil {
		log.Fatal(err)
		return
	}

	loc, _ := time.LoadLocation(cfg.Timezone)
	s := gocron.NewScheduler(loc)

	for _, job := range cfg.Jobs {
		if !job.Enabled {
			continue
		}

		j := job // 闭包安全

		task := func() {
			taskCtx := context.Background()
			if j.Timeout > 0 {
				var cancel context.CancelFunc
				taskCtx, cancel = context.WithTimeout(ctx, time.Duration(j.Timeout)*time.Second)
				defer cancel()
			}

			runCobraCommand(taskCtx, j.Command)
		}

		var gJob *gocron.Job

		switch j.Schedule.Type {
		case "cron":
			gJob, err = s.Cron(j.Schedule.Expr).Do(task)
		case "every":
			gJob, err = s.Every(j.Schedule.Expr).Do(task)
		}

		if err != nil {
			log.Printf("register job %s failed: %v", j.Name, err)
			continue
		}

		log.Printf("register job %s success with expr: %s", j.Name, j.Schedule.Expr)

		if j.Singleton {
			gJob.SingletonMode()
		}
	}

	s.StartAsync()

	// 监听 ctx 取消
	go func() {
		<-ctx.Done()
		log.Println("scheduler stopping....")
		sc.s.Stop()
	}()
}

func LoadConfig(path string) (*config.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg config.Config
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func runCobraCommand(ctx context.Context, cmd config.Command) {
	rootCmd.SetArgs(cmd.Args)
	rootCmd.SetContext(ctx)

	if err := rootCmd.Execute(); err != nil {
		log.Printf("command %v failed: %v", cmd.Args, err)
	}
}
