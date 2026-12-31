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

func TestIsProtectedExtensionAndFile(t *testing.T) {
	protected := []string{`C:\Windows`, `C:\Program Files`}

	if !IsProtectedExtension(`C:\Users\Test\app\library.dll`) {
		t.Fatalf("expected .dll to be protected")
	}
	if !IsProtectedExtension(`C:\Users\Test\driver.SYS`) {
		t.Fatalf("expected .SYS (case-insensitive) to be protected")
	}
	if !IsProtectedFile(`C:\Windows\Temp\helper.dll`, protected) {
		t.Fatalf("expected .dll inside Windows\\Temp to be protected")
	}
	if IsProtectedExtension(`C:\Users\Test\temp\cache.tmp`) {
		t.Fatalf("expected .tmp not to be protected")
	}
	if !IsProtectedExtension(`C:\Users\Test\CEF\widevinecdm.dll.sig`) {
		t.Fatalf("expected .sig to be protected")
	}
	if !IsProtectedFileName(`C:\Users\Test\WidevineCdm\4.10.2830.100\manifest.json`) {
		t.Fatalf("expected manifest.json to be protected")
	}
	if !IsAppDataInternalPath(`C:\Users\maxip\AppData\Local\CEF\User Data\WidevineCdm\manifest.json`) {
		t.Fatalf("expected internal AppData\\Local path to be protected")
	}
	if IsAppDataInternalPath(`C:\Users\maxip\AppData\Local\Temp\foo.tmp`) {
		t.Fatalf("expected AppData\\Local\\Temp not to be treated as internal app data")
	}
	if !IsProtectedExtension(`C:\Riot Games\VALORANT\live\ShooterGame\Content\Paks\pakchunk10-WindowsClient.ucas`) {
		t.Fatalf("expected .ucas game asset to be protected")
	}
}
