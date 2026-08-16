package command

import (
	"bookkeeping-cli/internal/config"
	"bookkeeping-cli/internal/service"
	"bookkeeping-cli/internal/store"

	"github.com/spf13/cobra"
)

func NewListCommand(opts *config.Options) *cobra.Command {
	var month, category string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "查看账目列表",
		Long:  "按日期倒序查看账目，可使用月份或分类过滤。",
		Example: `  bookkeeping list
  bookkeeping list --month 2026-08
  bookkeeping list --category 餐饮`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ledger := service.New(store.New(config.ResolveDataPath(opts.DataPath)))
			entries, err := ledger.List(service.ListOptions{
				Month:    month,
				Category: category,
			})
			if err != nil {
				return err
			}
			printEntries(entries)
			return nil
		},
	}

	cmd.Flags().StringVar(&month, "month", "", "过滤月份，格式 YYYY-MM")
	cmd.Flags().StringVar(&category, "category", "", "过滤分类")
	return cmd
}
