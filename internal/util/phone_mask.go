package util

import "regexp"

// phoneRegex 匹配中国手机号码（1开头，第二位3-9，共11位）
var phoneRegex = regexp.MustCompile(`1[3-9]\d{9}`)

// MaskPhoneNumbers 脱敏文本中的手机号
// 例如："联系电话：13812345678" -> "联系电话：138****5678"
func MaskPhoneNumbers(text string) string {
	return phoneRegex.ReplaceAllStringFunc(text, func(phone string) string {
		if len(phone) == 11 {
			return phone[:3] + "****" + phone[7:]
		}
		return phone
	})
}

// MaskPhone 脱敏单个手机号
// 例如："13812345678" -> "138****5678"
func MaskPhone(phone string) string {
	if len(phone) != 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}
