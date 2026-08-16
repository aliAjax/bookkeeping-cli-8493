package command

import (
	"bookkeeping-cli/internal/config"
	"bookkeeping-cli/internal/service"
	"bookkeeping-cli/internal/store"

	"github.com/spf13/cobra"
)

func NewCategoryCommand(opts *config.Options) *cobra.Command {
	var month string

	cmd := &cobra.Command{
		Use:   "category",
		Short: "按分类统计",
		Long:  "按分类统计收入、支出和净额；默认统计全部账目，可指定月份。",
		Example: `  bookkeeping category
  bookkeeping category --month 2026-08`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ledger := service.New(store.New(config.ResolveDataPath(opts.DataPath)))
			stats, err := ledger.CategoryStats(month)
			if err != nil {
				return err
			}
			printCategoryStats(stats)
			return nil
		},
	}

	cmd.Flags().StringVar(&month, "month", "", "统计月份，格式 YYYY-MM；缺省统计全部账目")
	return cmd
}
