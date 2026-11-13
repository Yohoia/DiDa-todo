package service

import (
	_ "embed"
	"fmt"
	"html"
	"strings"
)

const verificationEmailSubject = "DiDa 登录验证码 / Sign-in code"

//go:embed email_assets/verification.html
var verificationHTML string

//go:embed email_assets/dida-wordmark.png
var verificationWordmark []byte

func verificationEmailHTML(code string) string {
	return strings.ReplaceAll(verificationHTML, "{{CODE}}", html.EscapeString(code))
}

func verificationEmailText(code string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "DiDa 登录验证码 / Sign-in code: %s\n\n", code)
	b.WriteString("请使用此验证码登录 DiDa。验证码 5 分钟内有效，请勿转发给任何人。\n")
	b.WriteString("Use this code to sign in to DiDa. It expires in 5 minutes. Never share it.\n\n")
	b.WriteString("如果你没有尝试登录，请忽略此邮件。\nIf you did not request this code, you can ignore this email.\n")
	return b.String()
}
