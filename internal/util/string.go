/**
 * @Time: 2023/8/1 15:07
 * @Author: varluffy
 */

package util

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// 优化prompt，将其中换行替换成句号
func OptimizePrompt(prompt string) string {
	prompt = strings.ReplaceAll(prompt, "\r\n", "。")
	prompt = strings.ReplaceAll(prompt, "\n", "。")
	prompt = strings.ReplaceAll(prompt, "\r", "。")
	return prompt
}

// UpperCaseFirst converts the first character of a string to uppercase.
func UpperCaseFirst(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

type NumericStrings []string

func (ns NumericStrings) Len() int {
	return len(ns)
}

func (ns NumericStrings) Swap(i, j int) {
	ns[i], ns[j] = ns[j], ns[i]
}

func (ns NumericStrings) Less(i, j int) bool {
	// 将字符串转换为数值进行比较
	numI, errI := strconv.Atoi(ns[i])
	numJ, errJ := strconv.Atoi(ns[j])
	if errI != nil || errJ != nil {
		// 如果转换失败，按字典序比较
		return ns[i] < ns[j]
	}
	return numI < numJ
}

// FilterText 字符串过滤
func FilterText(input string) string {
	// 定义正则表达式来匹配表格行
	tableRegex := regexp.MustCompile(`(?m)^\|.*\|$`)
	// 定义正则表达式来匹配图标（表情符号）
	iconRegex := regexp.MustCompile(`[\x{1F600}-\x{1F64F}]|[\x{1F300}-\x{1F5FF}]|[\x{1F680}-\x{1F6FF}]|[\x{2600}-\x{26FF}]`)
	// 定义正则表达式来匹配HTML标签
	htmlTagRegex := regexp.MustCompile(`<[^>]*>`)
	// 定义正则表达式来匹配URL链接
	urlRegex := regexp.MustCompile(`https?://[^\s]+`)
	// 定义正则表达式来匹配#号 匹配方括号内的任意一个字符
	hashRegex := regexp.MustCompile(`[#*]`)

	// 使用正则表达式替换匹配的内容为空字符串
	filteredText := tableRegex.ReplaceAllString(input, "")
	filteredText = iconRegex.ReplaceAllString(filteredText, "")
	filteredText = htmlTagRegex.ReplaceAllString(filteredText, "")
	filteredText = urlRegex.ReplaceAllString(filteredText, "")
	filteredText = hashRegex.ReplaceAllString(filteredText, "")

	return filteredText
}
