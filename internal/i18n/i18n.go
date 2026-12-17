// Package i18n provides small, dependency-free UI message localization.
// The language is detected from CLISESH_LANG and then the usual locale
// environment variables. English is the fallback for unknown languages.
package i18n

import (
	"fmt"
	"os"
	"strings"
)

// Language identifies a supported UI language.
type Language string

const (
	English Language = "en"
	Chinese Language = "zh-CN"
)

var current = Detect()

// sprintf is kept behind a variable so static printf-wrapper analysis does not
// mistake T's message key for a format string.
var sprintf = fmt.Sprintf

// Detect resolves the UI language from the process environment.
func Detect() Language {
	for _, key := range []string{"CLISESH_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
		if v == "" {
			continue
		}
		if strings.HasPrefix(v, "zh") {
			return Chinese
		}
		if strings.HasPrefix(v, "en") {
			return English
		}
	}
	return English
}

// SetLanguage overrides the active language. It is primarily useful in tests.
func SetLanguage(lang Language) {
	if lang == "" {
		lang = English
	}
	current = lang
}

// Current returns the active language.
func Current() Language { return current }

// T formats the localized message for key. Unknown keys fall back to English
// and then to the key itself, which keeps missing translations visible.
func T(key string, args ...any) string {
	lang := current
	if m, ok := catalogs[lang]; ok {
		if s, ok := m[key]; ok {
			if len(args) > 0 {
				return sprintf(s, args...)
			}
			return s
		}
	}
	if s, ok := catalogs[English][key]; ok {
		if len(args) > 0 {
			return sprintf(s, args...)
		}
		return s
	}
	if len(args) > 0 {
		return sprintf(key, args...)
	}
	return key
}

var catalogs = map[Language]map[string]string{
	English: {
		"app.title": " clisesh — %s ",

		"status.filter":               " Filter: ",
		"status.marked":               " %d marked",
		"status.sessions":             " %d session(s)",
		"status.already_summarizing":  "already summarizing selected session(s)",
		"status.summarizing":          "%s (%d/%d): %d session(s)…",
		"status.summarizing_verb":     "summarizing",
		"status.resummarizing_verb":   "re-summarizing",
		"status.summarize_failed":     "summarize failed: %s",
		"status.resume_failed":        "resume failed: CLI not found",
		"status.delete_failed":        "delete failed: %s",
		"status.deleted":              "deleted %d session(s)",
		"status.description_updated":  "description updated",
		"status.cannot_delete_active": "cannot delete active session(s)",
		"status.summarized":           "summarized %d session(s)",
		"status.show_error":           "view error",

		"placeholder.summarizing":    "Summarizing…",
		"placeholder.queued":         "Queued for summary…",
		"placeholder.no_description": "No description",

		"action.resume":               "resume",
		"action.mark":                 "mark",
		"action.filter":               "filter",
		"action.info":                 "info",
		"action.edit":                 "edit",
		"action.resummarize":          "re-summarize",
		"action.delete":               "delete",
		"action.quit":                 "quit",
		"action.clear":                "clear",
		"action.apply":                "apply",
		"action.nav":                  "nav",
		"action.close":                "close",
		"action.save":                 "save",
		"action.cancel":               "cancel",
		"action.scroll":               "scroll",
		"action.confirm":              "confirm",
		"action.delete_prompt":        " Delete %d session(s)? ",
		"action.delete_prompt_active": " Delete %d session(s) (active skipped)? ",
		"action.press_close":          " press any key to close ",

		"dialog.info.title":        "Session Information",
		"dialog.info.id":           "ID:",
		"dialog.info.age":          "Age:",
		"dialog.info.provider":     "Provider:",
		"dialog.info.directory":    "Directory:",
		"dialog.info.status":       "Status:",
		"dialog.info.inactive":     "inactive",
		"dialog.info.active":       "active (locked)",
		"dialog.info.description":  "Description:",
		"dialog.info.scroll_range": " [%d-%d/%d]  ",
		"dialog.info.close":        "close",

		"dialog.error.title":           "⚠ Operation Failure Details",
		"dialog.error.resume_title":    "⚠ Cannot Resume Session: CLI Not Found",
		"dialog.error.summarize_title": "⚠ Summarization Failure Details",
		"dialog.error.no_details":      "(no error details available)",
		"dialog.error.scroll_range":    " [Lines %d-%d of %d]  ",
		"dialog.error.close":           "close",

		"dialog.edit.title":   "Edit Session Description",
		"dialog.edit.session": "Session:",
		"dialog.edit.prompt":  "Description: ",
		"dialog.edit.save":    "save",
		"dialog.edit.cancel":  "cancel",

		"footer.filter.nav":  "nav",
		"footer.filter.info": "info",
		"footer.filter.type": "(type to filter)",
		"footer.edit.save":   "save",
		"footer.edit.cancel": "cancel",
	},
	Chinese: {
		"app.title": " clisesh — %s ",

		"status.filter":               " 筛选: ",
		"status.marked":               " 已标记 %d 项",
		"status.sessions":             " %d 个会话",
		"status.already_summarizing":  "所选会话已在摘要中",
		"status.summarizing":          "%s (%d/%d)：%d 个会话…",
		"status.summarizing_verb":     "正在生成摘要",
		"status.resummarizing_verb":   "正在重新生成摘要",
		"status.summarize_failed":     "摘要失败: %s",
		"status.resume_failed":        "恢复失败: 找不到 CLI",
		"status.delete_failed":        "删除失败: %s",
		"status.deleted":              "已删除 %d 个会话",
		"status.description_updated":  "描述已更新",
		"status.cannot_delete_active": "无法删除正在运行的会话",
		"status.summarized":           "已完成 %d 个会话的摘要",
		"status.show_error":           "查看错误",

		"placeholder.summarizing":    "正在生成摘要…",
		"placeholder.queued":         "等待生成摘要…",
		"placeholder.no_description": "无描述",

		"action.resume":               "恢复",
		"action.mark":                 "标记",
		"action.filter":               "筛选",
		"action.info":                 "信息",
		"action.edit":                 "编辑",
		"action.resummarize":          "重新摘要",
		"action.delete":               "删除",
		"action.quit":                 "退出",
		"action.clear":                "清除",
		"action.apply":                "应用",
		"action.nav":                  "导航",
		"action.close":                "关闭",
		"action.save":                 "保存",
		"action.cancel":               "取消",
		"action.scroll":               "滚动",
		"action.confirm":              "确认删除",
		"action.delete_prompt":        " 删除 %d 个会话？ ",
		"action.delete_prompt_active": " 删除 %d 个会话（跳过运行中的）？ ",
		"action.press_close":          " 按任意键关闭 ",

		"dialog.info.title":        "会话信息",
		"dialog.info.id":           "ID:",
		"dialog.info.age":          "时间:",
		"dialog.info.provider":     "提供方:",
		"dialog.info.directory":    "目录:",
		"dialog.info.status":       "状态:",
		"dialog.info.inactive":     "未运行",
		"dialog.info.active":       "运行中（已锁定）",
		"dialog.info.description":  "描述:",
		"dialog.info.scroll_range": " [%d-%d/%d]  ",
		"dialog.info.close":        "关闭",

		"dialog.error.title":           "⚠ 操作失败详情",
		"dialog.error.resume_title":    "⚠ 无法恢复会话：找不到 CLI",
		"dialog.error.summarize_title": "⚠ 摘要失败详情",
		"dialog.error.no_details":      "（没有错误详情）",
		"dialog.error.scroll_range":    " [第 %d-%d 行，共 %d 行]  ",
		"dialog.error.close":           "关闭",

		"dialog.edit.title":   "编辑会话描述",
		"dialog.edit.session": "会话:",
		"dialog.edit.prompt":  "描述: ",
		"dialog.edit.save":    "保存",
		"dialog.edit.cancel":  "取消",

		"footer.filter.nav":  "导航",
		"footer.filter.info": "信息",
		"footer.filter.type": "（输入以筛选）",
		"footer.edit.save":   "保存",
		"footer.edit.cancel": "取消",
	},
}
