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
}
