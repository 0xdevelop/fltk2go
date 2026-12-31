package lang

import (
	"os"
	"runtime"
	"strings"
)

// Language 表示支持的语言类型
type Language string

const (
	// LangEnglish 英语
	LangEnglish Language = "en"
	// LangChinese 中文
	LangChinese Language = "zh"
)

var (
	currentLang  Language
	langDetected bool
)

// DetectLanguage 按环境变量检测系统语言，结果会缓存。
func DetectLanguage() Language {
	if langDetected {
		return currentLang
	}

	var lang Language = LangEnglish

	switch runtime.GOOS {
	case "windows":
		langID := os.Getenv("LANG")
		if langID == "" {
			langID = os.Getenv("LC_ALL")
		}
		if langID == "" {
			langID = os.Getenv("LC_MESSAGES")
		}
		if langID == "" {
			langID = os.Getenv("LANGUAGE")
		}
		if strings.HasPrefix(langID, "zh") {
			lang = LangChinese
		}
	case "darwin":
		langID := os.Getenv("LANG")
		if strings.HasPrefix(langID, "zh") {
			lang = LangChinese
		}
	case "linux":
		langID := os.Getenv("LANG")
		if strings.HasPrefix(langID, "zh") {
			lang = LangChinese
		}
	}

	currentLang = lang
	langDetected = true
	return lang
}

// GetCurrentLanguage 获取当前使用的语言
func GetCurrentLanguage() Language {
	return DetectLanguage()
}

// SetLanguage 手动设置语言偏好
func SetLanguage(lang Language) {
	currentLang = lang
	langDetected = true
}

// IsChinese 检查当前是否使用中文
func IsChinese() bool {
	return DetectLanguage() == LangChinese
}

// GetIncludePath 根据语言获取头文件路径
func GetIncludePath() string {
	if IsChinese() {
		return "libs/fltk/include_cn"
	}
	return "libs/fltk/include"
}
