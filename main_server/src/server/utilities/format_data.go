package utilities

import (
	"encoding/json"
)

func FormatJson(v any) string {    // FormatJson 辅助函数，用于美化输出
	b, _ := json.MarshalIndent(v, "", "  ")

	return string(b)
}