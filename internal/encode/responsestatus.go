package encode

import (
	"github.com/pkg/errors"
)

type ResStatus string

var ResponseMessage = map[ResStatus]int{
	Invalid:        400,
	InvalidParams:  400,
	ErrParamsPhone: 400,
	ErrBadRoute:    404,
	ErrSystem:      500,
	ErrNotfound:    404,
	ErrLimiter:     429,
	ErrForbidden:   403,

	// 账户相关
	ErrAccountNotFound:    404,
	ErrAccountLogin:       401,
	ErrAccountLoginIsNull: 400,
	ErrAccountNotLogin:    401,
	ErrAccountASD:         403,
	ErrAccountLocked:      403,
	ErrAuthNotLogin:       401,
	ErrAuthLogin:          401,

	// 项目模块
	ErrProjectNotFound:      404,
	ErrOrgProjectNotFound:   404,
	ErrPermissionDenied:     403,
	ErrInvalidStatus:        400,
	ErrStatusNotFound:       404,
	ErrOrganizationNotFound: 404,
	ErrNotOrgMember:         403,

	// 机构模块
	ErrMemberNotFound: 404,
	ErrInviteNotFound: 404,
	ErrInviteExpired:  400,
	ErrInviteInactive: 400,
	ErrAlreadyMember:  400,

	// 认证模块
	ErrCaptchaInvalid:     400,
	ErrSMSCodeInvalid:     400,
	ErrSMSCodeExpired:     400,
	ErrSMSSendTooFrequent: 429,
	ErrWechatAuthFailed:   401,
	ErrWechatAlreadyBound: 400,
	ErrTempTokenInvalid:   400,
	ErrAccountDisabled:    403,

	// 对话模块
	ErrConversationNotFound: 404,
	ErrMessageNotFound:      404,
	ErrAttachmentNotFound:   404,
	ErrEmptyMessage:         400,

	// 分享模块
	ErrShareNotFound: 404,
	ErrShareExpired:  400,
	ErrShareDisabled: 400,

	// 营销模块
	ErrMarketingContentNotFound: 404,

	// 管理端模块
	ErrManagerForbidden:         403,
	ErrUserAlreadyHasSysAccount: 400,
	ErrRoleInUse:                400,
	ErrCannotDeleteSuperAdmin:   400,
	ErrRoleNotFound:             404,
}

const (
	// 公共错误信息
	Invalid                 ResStatus = "invalid"
	InvalidParams           ResStatus = "请求参数错误"
	ErrNotfound             ResStatus = "不存在"
	ErrBadRoute             ResStatus = "请求路由错误"
	ErrParamsPhone          ResStatus = "手机格式不正确"
	ErrParamsNamespace      ResStatus = "项目空间不能为空"
	ErrParamsService        ResStatus = "服务不能为空"
	ErrLimiter              ResStatus = "请求过于频繁，请稍后再试"
	ErrServerStartDbConnect ResStatus = "数据库连接失败"
	ErrAuthTimeout          ResStatus = "授权已过期"

	// 中间件错误信息
	ErrSystem                  ResStatus = "系统错误"
	ErrAccountNotLogin         ResStatus = "用户没登录"
	ErrAuthNotLogin            ResStatus = "请先登录"
	ErrAccountLoginIsNull      ResStatus = "用户名和密码不能为空"
	ErrAccountLogin            ResStatus = "用户名或密码错误"
	ErrAccountNotFound         ResStatus = "账号不存在, 请联系管理员"
	ErrAccountASD              ResStatus = "权限验证失败"
	ErrAccountLocked           ResStatus = "用户已被锁定"
	ErrAccountUpdate           ResStatus = "用户更新失败"
	ErrAuthLogin               ResStatus = "登录失败"
	ErrAuthCheckCaptchaCode    ResStatus = "图形验证码错误"
	ErrAuthCheckCaptchaNotnull ResStatus = "图形验证码不能为空"
	ErrTenantNotFound          ResStatus = "租户不存在"
	ErrForbidden               ResStatus = "无权访问"
	ErrPermissionDenied        ResStatus = "无权限执行此操作"
	ErrAccountDisabled         ResStatus = "账户已禁用"

	// 项目模块错误
	ErrProjectNotFound      ResStatus = "项目不存在"
	ErrOrgProjectNotFound   ResStatus = "机构项目关联不存在"
	ErrInvalidStatus        ResStatus = "无效的状态"
	ErrStatusNotFound       ResStatus = "状态记录不存在"
	ErrOrganizationNotFound ResStatus = "机构不存在"
	ErrNotOrgMember         ResStatus = "非机构成员"

	// 机构模块错误
	ErrMemberNotFound ResStatus = "成员不存在"
	ErrInviteNotFound ResStatus = "邀请不存在"
	ErrInviteExpired  ResStatus = "邀请已过期"
	ErrInviteInactive ResStatus = "邀请已失效"
	ErrAlreadyMember  ResStatus = "已是机构成员"

	// 认证模块错误
	ErrCaptchaInvalid     ResStatus = "图形验证码错误"
	ErrSMSCodeInvalid     ResStatus = "验证码错误"
	ErrSMSCodeExpired     ResStatus = "验证码已过期"
	ErrSMSSendTooFrequent ResStatus = "验证码发送过于频繁，请稍后再试"
	ErrWechatAuthFailed   ResStatus = "微信授权失败"
	ErrWechatAlreadyBound ResStatus = "该微信已绑定其他账户"
	ErrTempTokenInvalid   ResStatus = "临时凭证无效或已过期"

	// 对话模块错误
	ErrConversationNotFound ResStatus = "对话不存在"
	ErrMessageNotFound      ResStatus = "消息不存在"
	ErrAttachmentNotFound   ResStatus = "附件不存在"
	ErrEmptyMessage         ResStatus = "消息内容不能为空"

	// 分享模块错误
	ErrShareNotFound ResStatus = "分享不存在"
	ErrShareExpired  ResStatus = "分享已过期"
	ErrShareDisabled ResStatus = "分享已禁用"

	// 营销模块错误
	ErrMarketingContentNotFound ResStatus = "营销内容不存在"

	// 管理端模块错误
	ErrManagerForbidden         ResStatus = "无管理端访问权限"
	ErrUserAlreadyHasSysAccount ResStatus = "该用户已有系统账户"
	ErrRoleInUse                ResStatus = "该角色正在使用中，无法删除"
	ErrCannotDeleteSuperAdmin   ResStatus = "超级管理员角色不可删除"
	ErrRoleNotFound             ResStatus = "角色不存在"
)

func (c ResStatus) String() string {
	return string(c)
}

func (c ResStatus) Error() error {
	return errors.New(string(c))
}

func (c ResStatus) Wrap(err error) error {
	return errors.Wrap(err, string(c))
}
