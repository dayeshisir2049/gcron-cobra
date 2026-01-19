package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	cfgFile string
)

// rootCmd 是整个 CLI 的根命令
var rootCmd = &cobra.Command{
	Use:   "app",
	Short: "A script tool with cobra + gocron",
	Long: `A production-ready script application.

It supports:
- Run tasks manually via CLI
- Run tasks by scheduler (gocron)
- Share the same business logic`,
	SilenceUsage:  true, // 出错时不打印 usage
	SilenceErrors: true, // 统一错误处理
}

// Execute 是 main.go 唯一调用的入口
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// 全局 flags（所有子命令都可用）
	rootCmd.PersistentFlags().StringVar(
		&cfgFile,
		"config",
		"",
		"config file (default is ./config.yaml)",
	)

	// 可以在这里统一初始化配置、日志等
	cobra.OnInitialize(initConfig)
}

// initConfig 用于统一初始化配置
func initConfig() {
	if cfgFile != "" {
		fmt.Println("use config file:", cfgFile)
	} else {
		fmt.Println("use default config")
	}

	// TODO:
	// 1. 加载配置文件
	// 2. 初始化日志（zap / slog）
	// 3. 初始化数据库 / redis（如果需要）
}
