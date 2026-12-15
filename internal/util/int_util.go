package util

import "fmt"

func SafeIntPointerToString(number *int64) string {
	if number == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *number)
}

func Int64NilP(nr int64) *int64 {
	if nr == 0 {
		return nil
	}
	return &nr
}
