package command

import (
	"fmt"
	"time"

	"bookkeeping-cli/internal/config"
	"bookkeeping-cli/internal/service"
	"bookkeeping-cli/internal/store"

	"github.com/spf13/cobra"
)

func NewAddCommand(opts *config.Options) *cobra.Command {
	var amount, category, date, note string

	cmd := &cobra.Command{
		Use:   "add",
		Short: "新增一条账目",
		Long:  "新增一条账目。金额为正表示收入，为负表示支出；金额最多保留两位小数。",
		Example: `  bookkeeping add --amount 120.50 --category 工资 --date 2026-08-16 --note "八月工资"
  bookkeeping add --amount -38.00 --category 餐饮 --date 2026-08-16 --note "午饭"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ledger := service.New(store.New(config.ResolveDataPath(opts.DataPath)))
			entry, err := ledger.Add(amount, category, date, note)
			if err != nil {
				return err
			}
			fmt.Printf("已新增账目: %s | %s | %s | %s | %s\n",
				entry.ID, entry.Date, entry.Category, entry.Amount.String(), entry.Note)
			return nil
		},
	}

	cmd.Flags().StringVar(&amount, "amount", "", "金额，正数为收入，负数为支出")
	cmd.Flags().StringVar(&category, "category", "", "分类，例如餐饮、工资、交通")
	cmd.Flags().StringVar(&date, "date", time.Now().Format("2006-01-02"), "账目日期，格式 YYYY-MM-DD")
	cmd.Flags().StringVar(&note, "note", "", "备注")
	_ = cmd.MarkFlagRequired("amount")
	_ = cmd.MarkFlagRequired("category")
	return cmd
}
