package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

var cronCmd = &cobra.Command{
	Use:   "cron",
	Short: "run as cron scheduler",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Println("cron mode start")

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		sc := New()
		sc.Start(ctx)

		// 捕获信号
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

		select {
		case sig := <-sigCh:
			log.Println("signal received", sig)
		}

		// 通知 scheduler 停止
		cancel()

		// 给任务一点收尾时间
		log.Println("waiting tasks to finish...")
		time.Sleep(5 * time.Second)

		log.Println("cron shutdown complete")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(cronCmd)
}
