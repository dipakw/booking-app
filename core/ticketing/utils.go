package ticketing

func valueOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func valueOrZero(v *int32) int32 {
	if v == nil {
		return 0
	}
	return *v
}
