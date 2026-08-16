package model

import "bookkeeping-cli/pkg/money"

func Net(income, expense money.Amount) money.Amount {
	return income + expense
}
