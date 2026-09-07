package locale

import (
	"testing"
)

func TestLocaleLoadingAndKeys(t *testing.T) {
	// 1. Test English locale
	if err := SetLocale("en"); err != nil {
		t.Fatalf("failed to set locale en: %v", err)
	}

	appDesc := T("cli.description")
	if appDesc == "" || appDesc == "description" {
		t.Errorf("unexpected en cli.description: %s", appDesc)
	}

	cobraUsage := T("cobra.usage")
	if cobraUsage != "Usage" {
		t.Errorf("expected en cobra.usage 'Usage', got '%s'", cobraUsage)
	}

	// 2. Test Russian locale
	if err := SetLocale("ru"); err != nil {
		t.Fatalf("failed to set locale ru: %v", err)
	}

	cobraUsageRU := T("cobra.usage")
	if cobraUsageRU != "Использование" {
		t.Errorf("expected ru cobra.usage 'Использование', got '%s'", cobraUsageRU)
	}

	// Reset back to English
	_ = SetLocale("en")
}
