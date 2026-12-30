package windows

import "testing"

func TestIsProtectedPath(t *testing.T) {
	protected := []string{`C:\Windows`, `C:\Program Files`}

	if !IsProtectedPath(`C:\Windows\System32\drivers\etc\hosts`, protected) {
		t.Fatalf("expected Windows subpath to be protected")
	}
	if !IsProtectedPath(`c:\program files`, protected) {
		t.Fatalf("expected case-insensitive exact match to be protected")
	}
	if IsProtectedPath(`D:\Downloads\sample.zip`, protected) {
		t.Fatalf("expected unrelated path not to be protected")
	}
	if IsProtectedPath(`C:\Windows\Temp\abc.tmp`, protected) {
		t.Fatalf("expected Windows\\Temp to be allowed for scanning and cleanup")
	}
	if IsProtectedPath(`C:\Windows\Prefetch\APP.pf`, protected) {
		t.Fatalf("expected Windows\\Prefetch to be allowed for scanning and cleanup")
	}
	if IsProtectedPath(`C:\Windows\SoftwareDistribution\Download\pkg.cab`, protected) {
		t.Fatalf("expected Windows Update download cache to be allowed")
	}
}
