package cli

import (
	"bookkeeping-cli/internal/command"
	"bookkeeping-cli/internal/config"

	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	opts := &config.Options{}

	root := &cobra.Command{
		Use:           "bookkeeping",
		Short:         "本地命令行记账工具",
		Long:          "记录每天的收入和支出，支持新增、查看、汇总、分类统计和删除账目。",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().StringVar(
		&opts.DataPath,
		"data",
		"",
		"数据文件路径；也可使用环境变量 BOOKKEEPING_DATA",
	)
	root.CompletionOptions.DisableDefaultCmd = true

	root.AddCommand(
		command.NewAddCommand(opts),
		command.NewListCommand(opts),
		command.NewSummaryCommand(opts),
		command.NewCategoryCommand(opts),
		command.NewDeleteCommand(opts),
	)
	return root
}

func Execute() error {
	return NewRootCommand().Execute()
}
