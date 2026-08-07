package referral

import "time"

// CodeResponse 推荐码响应
type CodeResponse struct {
	Code     string `json:"code"`
	ShareURL string `json:"shareUrl"`
}

// StatsResponse 推荐统计响应
type StatsResponse struct {
	TotalReferrals   int64  `json:"totalReferrals"`
	PendingReferrals int64  `json:"pendingReferrals"`
	MonthlyReferrals int64  `json:"monthlyReferrals"`
	Code             string `json:"code"`
}

// ListRequest 推荐列表请求
type ListRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

// ListResponse 推荐列表响应
type ListResponse struct {
	Total int64          `json:"total"`
	List  []ReferralItem `json:"list"`
}

// ReferralItem 推荐列表项
type ReferralItem struct {
	Phone     string     `json:"phone"`
	Nickname  string     `json:"nickname,omitempty"`
	Avatar    string     `json:"avatar,omitempty"`
	Channel   string     `json:"channel"`
	Status    string     `json:"status"`
	CreatedAt *time.Time `json:"createdAt"`
}

// ShareConfigRequest 微信JS-SDK分享配置请求
type ShareConfigRequest struct {
	URL string `json:"url" validate:"required"`
}

// ShareConfigResponse 微信JS-SDK分享配置响应
type ShareConfigResponse struct {
	AppId     string `json:"appId"`
	Timestamp int64  `json:"timestamp"`
	NonceStr  string `json:"nonceStr"`
	Signature string `json:"signature"`
	ShareURL  string `json:"shareUrl"`
	Code      string `json:"code"`
}

// QRCodeRequest 二维码请求
type QRCodeRequest struct {
	Type string `json:"type"` // wechat | url
}

// QRCodeResponse 二维码响应
type QRCodeResponse struct {
	Type      string `json:"type"`
	QRCodeURL string `json:"qrcodeUrl"`
	Code      string `json:"code"`
}
