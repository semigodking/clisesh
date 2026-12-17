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

func TestDetectChineseLocale(t *testing.T) {
	t.Setenv("CLISESH_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "zh_CN.UTF-8")
	if got := Detect(); got != Chinese {
		t.Fatalf("Detect() = %q, want %q", got, Chinese)
	}
	t.Setenv("CLISESH_LANG", "en_US.UTF-8")
	if got := Detect(); got != English {
		t.Fatalf("CLISESH_LANG override = %q, want English", got)
	}
}
