package util

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// ConvertSingleQuotesToDouble 替换单引号为双引号，但不影响内容
func ConvertSingleQuotesToDouble(jsonStr string) (string, error) {
	// 使用正则表达式匹配 JSON 键和值的单引号
	re := regexp.MustCompile(`'([^']*?)'`)

	// 替换匹配到的单引号为双引号
	converted := re.ReplaceAllStringFunc(jsonStr, func(match string) string {
		// 将单引号替换为双引号
		return strings.Replace(match, "'", "\"", -1)
	})

	// 验证转换后的 JSON 是否有效
	var js map[string]interface{}
	if err := json.Unmarshal([]byte(converted), &js); err != nil {
		return "", fmt.Errorf("invalid JSON after conversion: %v", err)
	}

	return converted, nil
}
