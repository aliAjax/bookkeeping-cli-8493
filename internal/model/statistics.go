package model

import "sort"

type CategoryIndex map[string]*CategoryStat

func NewCategoryIndex() CategoryIndex {
	return CategoryIndex{}
}

func (idx CategoryIndex) Add(entry Entry) {
	stat := idx[entry.Category]
	if stat == nil {
		stat = &CategoryStat{Category: entry.Category}
		idx[entry.Category] = stat
	}
	if entry.Amount > 0 {
		stat.Income += entry.Amount
	} else {
		stat.Expense += -entry.Amount
	}
}

func (idx CategoryIndex) Sorted() []CategoryStat {
	result := make([]CategoryStat, 0, len(idx))
	for _, stat := range idx {
		stat.Net = stat.Income - stat.Expense
		result = append(result, *stat)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Net != result[j].Net {
			return result[i].Net > result[j].Net
		}
		return result[i].Category < result[j].Category
	})
	return result
}
