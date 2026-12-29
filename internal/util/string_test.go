package util

import (
	"fmt"
	"testing"
)

func TestFilterText(t *testing.T) {
	text := `
### 📅 今日日程安排
| 时间 | 标题 | 地点 | 状态 |
|------|------|------|------|
| 18:00 | 会议室提醒 | 会议室 | 未开始 |
| 18:00 | 喝水提醒 | - | 未开始（每周四） |
| 20:00 | 用餐提醒 | - | 未开始 |

💡 提示：
- 所有提醒都会提前15分钟通知您
- 现在是16:58，距离下一个提醒还有约1小时 go 写个代码过滤规则，将文本中的表格，特殊符号，图标等 过虑掉
`

	filteredText := FilterText(text)

	fmt.Println(filteredText)

}
