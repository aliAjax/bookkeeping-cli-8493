package command

import (
	"fmt"

	"bookkeeping-cli/internal/config"
	"bookkeeping-cli/internal/service"
	"bookkeeping-cli/internal/store"

	"github.com/spf13/cobra"
)

func NewDeleteCommand(opts *config.Options) *cobra.Command {
	var id string

	cmd := &cobra.Command{
		Use:     "delete",
		Short:   "删除一条账目",
		Long:    "按账目 id 删除错账。可先使用 list 查看账目 id。",
		Example: `  bookkeeping delete --id e-20260816-123456-abcd1234`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ledger := service.New(store.New(config.ResolveDataPath(opts.DataPath)))
			deleted, err := ledger.Delete(id)
			if err != nil {
				return err
			}
			fmt.Printf("已删除账目: %s | %s | %s | %s | %s\n",
				deleted.ID, deleted.Date, deleted.Category, deleted.Amount.String(), deleted.Note)
			return nil
		},
	}

	cmd.Flags().StringVar(&id, "id", "", "要删除的账目 id")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}
