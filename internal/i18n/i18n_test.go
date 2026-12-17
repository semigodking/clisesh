package i18n

import "testing"

func TestChineseAndEnglishCatalogsHaveSameKeys(t *testing.T) {
	for key := range catalogs[English] {
		if _, ok := catalogs[Chinese][key]; !ok {
			t.Errorf("Chinese catalog missing key %q", key)
		}
	}
	for key := range catalogs[Chinese] {
		if _, ok := catalogs[English][key]; !ok {
			t.Errorf("English catalog missing key %q", key)
		}
	}
}

func TestDetectLanguage(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want Language
	}{
		{"defaults to english", map[string]string{}, English},
		{"lang zh", map[string]string{"LANG": "zh_CN.UTF-8"}, Chinese},
		{"lc_messages overrides lang", map[string]string{"LANG": "en_US.UTF-8", "LC_MESSAGES": "zh_CN.UTF-8"}, Chinese},
		{"lc_all C stops fallback to zh lang", map[string]string{"LC_ALL": "C", "LANG": "zh_CN.UTF-8"}, English},
		{"lc_messages POSIX stops fallback", map[string]string{"LC_MESSAGES": "POSIX", "LANG": "zh_CN.UTF-8"}, English},
		{"unsupported lc_all stops fallback", map[string]string{"LC_ALL": "fr_FR.UTF-8", "LANG": "zh_CN.UTF-8"}, English},
		{"clisesh lang zh", map[string]string{"CLISESH_LANG": "zh_CN.UTF-8"}, Chinese},
		{"clisesh lang overrides zh locale", map[string]string{"CLISESH_LANG": "en_US.UTF-8", "LANG": "zh_CN.UTF-8"}, English},
		{"unrecognized clisesh lang falls back english without locale fallback", map[string]string{"CLISESH_LANG": "fr_FR.UTF-8", "LANG": "zh_CN.UTF-8"}, English},
		{"blank clisesh lang ignored", map[string]string{"CLISESH_LANG": "  ", "LANG": "zh_CN.UTF-8"}, Chinese},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, key := range []string{"CLISESH_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
				t.Setenv(key, tc.env[key])
			}
			if got := Detect(); got != tc.want {
				t.Fatalf("Detect() = %q, want %q", got, tc.want)
			}
		})
	}
}
