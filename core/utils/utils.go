package utils

import "strconv"

func ParseInt64(v string, defaultValue, minVal, maxVal int64) int64 {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return defaultValue
	}

	if n < minVal || n > maxVal {
		return defaultValue
	}

	return n
}
