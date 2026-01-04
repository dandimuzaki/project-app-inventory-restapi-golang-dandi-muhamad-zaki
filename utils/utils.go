package utils

import (
	"fmt"
	"math"
)

func TotalPage(limit int, totalData int) int {
	if totalData <= 0 {
		return 0
	}

	flimit := float64(limit)
	fdata := float64(totalData)

	res := math.Ceil(fdata / flimit)

	return int(res)
}

func ErrNotFound(field string) error {
	return fmt.Errorf("%s not found", field)
}

func StrToBool (str string) bool {
	if str == "true" {
		return true
	}
	return false
}