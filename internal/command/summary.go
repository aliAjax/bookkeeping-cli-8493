package command

import (
	"time"

	"bookkeeping-cli/internal/config"
	"bookkeeping-cli/internal/service"
	"bookkeeping-cli/internal/store"

	"github.com/spf13/cobra"
)

func NewSummaryCommand(opts *config.Options) *cobra.Command {
	var month string

	cmd := &cobra.Command{
		Use:   "summary",
		Short: "查看本月收支汇总",
		Long:  "查看指定月份的收入、支出和结余；默认查看当前月份。",
		Example: `  bookkeeping summary
  bookkeeping summary --month 2026-08`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ledger := service.New(store.New(config.ResolveDataPath(opts.DataPath)))
			result, err := ledger.Summary(month)
			if err != nil {
				return err
			}
			printSummary(result)
			return nil
		},
	}

	cmd.Flags().StringVar(&month, "month", time.Now().Format("2006-01"), "统计月份，格式 YYYY-MM")
	return cmd
}
