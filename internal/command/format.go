package command

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"bookkeeping-cli/internal/model"
)

func printEntries(entries []model.Entry) {
	if len(entries) == 0 {
		fmt.Println("暂无账目")
		return
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\t日期\t分类\t金额\t备注")
	for _, entry := range entries {
		note := strings.TrimSpace(entry.Note)
		if note == "" {
			note = "-"
		}
		note = strings.ReplaceAll(note, "\n", " ")
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n",
			entry.ID,
			entry.Date,
			entry.Category,
			entry.Amount.String(),
			note,
		)
	}
	_ = writer.Flush()
}

func printSummary(summary model.Summary) {
	fmt.Printf("月份: %s\n", summary.Month)
	fmt.Printf("收入: %s\n", summary.Income.String())
	fmt.Printf("支出: %s\n", summary.Expense.String())
	fmt.Printf("结余: %s\n", summary.Balance.String())
}

func printCategoryStats(stats []model.CategoryStat) {
	if len(stats) == 0 {
		fmt.Println("暂无分类统计数据")
		return
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "分类\t收入\t支出\t净额")
	for _, stat := range stats {
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n",
			stat.Category,
			stat.Income.String(),
			stat.Expense.String(),
			model.Net(stat.Income, stat.Expense).String(),
		)
	}
	_ = writer.Flush()
}
