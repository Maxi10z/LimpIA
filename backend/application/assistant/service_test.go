package assistant

import (
	"testing"

	"smartcleaner/backend/infrastructure/windows"
)

func TestAskSafetyRules(t *testing.T) {
	svc := NewService(windows.NewProtectionAdapter())

	r1 := svc.Ask("¿es seguro borrar?", `C:\Windows\System32\kernel32.dll`, nil)
	if r1.Risk != RiskBlocked || r1.SafeToDelete {
		t.Fatalf("expected System32 file to be blocked, got %+v", r1)
	}

	r2 := svc.Ask("¿puedo borrarlo?", `C:\Windows\Temp\setup.tmp`, nil)
	if r2.Risk != RiskLow || !r2.SafeToDelete {
		t.Fatalf("expected Windows\\Temp file to be low risk and safe, got %+v", r2)
	}

	r3 := svc.Ask("¿qué es esto?", `C:\Windows\Prefetch\CHROME.EXE-1234.pf`, nil)
	if r3.Risk != RiskLow || !r3.SafeToDelete {
		t.Fatalf("expected Prefetch file to be low risk and safe, got %+v", r3)
	}

	r4 := svc.Ask("¿es seguro borrar?", `D:\Apps\tool.dll`, nil)
	if r4.Risk != RiskHigh || r4.SafeToDelete {
		t.Fatalf("expected .dll file to be high risk, got %+v", r4)
	}
}
