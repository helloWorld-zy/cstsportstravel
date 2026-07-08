package utils

import (
	"encoding/json"
)

func ParseStringArray(raw json.RawMessage) []string {
	if raw == nil {
		return nil
	}
	var arr []string
	_ = json.Unmarshal(raw, &arr)
	return arr
}
