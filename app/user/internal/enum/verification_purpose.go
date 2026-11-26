package enum

import (
	commonenum "common/pkg/enum"
	v1 "common/proto/gen/user/enum/v1"
)

type VerificationPurpose string

const (
	VerificationPurposeRegistration  VerificationPurpose = "registration"   // 注册账号
	VerificationPurposeLogin         VerificationPurpose = "login"          // 验证码登录
	VerificationPurposeUpdateEmail   VerificationPurpose = "update_email"   // 修改邮箱
	VerificationPurposeUpdatePhone   VerificationPurpose = "update_phone"   // 修改手机号
	VerificationPurposePasswordReset VerificationPurpose = "password_reset" // 密码找回
)

var VerificationPurposeMap = commonenum.NewMapping[VerificationPurpose, v1.VerificationPurpose](map[VerificationPurpose]commonenum.Entry[VerificationPurpose, v1.VerificationPurpose]{
	VerificationPurposeRegistration:  {Proto: v1.VerificationPurpose_VERIFICATION_PURPOSE_REGISTRATION},
	VerificationPurposeLogin:         {Proto: v1.VerificationPurpose_VERIFICATION_PURPOSE_LOGIN},
	VerificationPurposeUpdateEmail:   {Proto: v1.VerificationPurpose_VERIFICATION_PURPOSE_UPDATE_EMAIL},
	VerificationPurposeUpdatePhone:   {Proto: v1.VerificationPurpose_VERIFICATION_PURPOSE_UPDATE_PHONE},
	VerificationPurposePasswordReset: {Proto: v1.VerificationPurpose_VERIFICATION_PURPOSE_PASSWORD_RESET},
})

func (e VerificationPurpose) String() string {
	return string(e)
}
