package validator

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrCategoryRequired = errors.New("分类不能为空")
	ErrCategoryTooLong  = errors.New("分类不能超过 32 个字符")
	ErrCategoryInvalid  = errors.New("分类包含非法控制字符")
	ErrDateInvalid      = errors.New("日期格式必须为 YYYY-MM-DD，且必须是有效日期")
	ErrNoteTooLong      = errors.New("备注不能超过 500 个字符")
)

func ValidateCategory(category string) (string, error) {
	category = strings.TrimSpace(category)
	if category == "" {
		return "", ErrCategoryRequired
	}
	if !utf8.ValidString(category) {
		return "", ErrCategoryInvalid
	}
	if utf8.RuneCountInString(category) > 32 {
		return "", ErrCategoryTooLong
	}
	if strings.IndexFunc(category, unicode.IsControl) >= 0 {
		return "", ErrCategoryInvalid
	}
	return category, nil
}

func ValidateDate(date string) (string, error) {
	date = strings.TrimSpace(date)
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", ErrDateInvalid
	}
	if parsed.Format("2006-01-02") != date {
		return "", ErrDateInvalid
	}
	return date, nil
}

func ValidateNote(note string) (string, error) {
	note = strings.TrimSpace(note)
	if !utf8.ValidString(note) {
		return "", errors.New("备注包含非法 UTF-8 字符")
	}
	if utf8.RuneCountInString(note) > 500 {
		return "", ErrNoteTooLong
	}
	return note, nil
}

func ValidateMonth(month string) (string, error) {
	month = strings.TrimSpace(month)
	parsed, err := time.Parse("2006-01", month)
	if err != nil || parsed.Format("2006-01") != month {
		return "", errors.New("月份格式必须为 YYYY-MM")
	}
	return month, nil
}
