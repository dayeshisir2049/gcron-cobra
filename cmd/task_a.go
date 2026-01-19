package cmd

import (
	"context"

	"gcron-cobra/internal/service"

	"github.com/spf13/cobra"
)

var (
	taskADryRun bool
	taskALimit  int
)

var taskAcmd = &cobra.Command{
	Use:   "task-a",
	Short: "run task A once",
	RunE: func(cmd *cobra.Command, args []string) error {
		return service.RunTaskA(context.Background(), service.TaskAParams{
			DryRun: taskADryRun,
			Limit:  taskALimit,
		})
	},
}

func init() {
	taskAcmd.Flags().BoolVar(&taskADryRun, "dry-run", false, "dry run")
	taskAcmd.Flags().IntVar(&taskALimit, "limit", 0, "limit")
	//taskAcmd.Flags().IntVarP(&taskALimit, "limit", "l", 0, "limit")

	rootCmd.AddCommand(taskAcmd)
}
