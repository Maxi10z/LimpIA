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
	if !IsProtectedDotOrToolDir(`C:\Users\maxip\.gemini\bin\agy.exe`, false) {
		t.Fatalf("expected .gemini dot-dir file to be protected")
	}
	if !IsProtectedDotOrToolDir(`C:\Users\maxip\.docker\cli-plugins\docker-scout.exe`, false) {
		t.Fatalf("expected .docker dot-dir file to be protected")
	}
	if !IsProtectedDotOrToolDir(`C:\Users\maxip\.gradle\caches\9.0.0\gradle-api.jar`, false) {
		t.Fatalf("expected .gradle dot-dir file to be protected")
	}
	if !IsProtectedDotOrToolDir(`C:\Users\maxip\OneDrive\Documentos\GitHub\LimpIA\.git`, true) {
		t.Fatalf("expected .git directory to be protected")
	}
	if IsProtectedDotOrToolDir(`C:\Users\maxip\Downloads\archivo.zip`, false) {
		t.Fatalf("expected normal user Downloads file not to be treated as dot-dir")
	}
	if IsProtectedDirForWalk(`C:\Users\maxip\AppData\Local\Temp`, protected) {
		t.Fatalf("expected AppData\\Local\\Temp to be allowed during walk")
	}
	if !IsProtectedDirForWalk(`C:\Users\maxip\AppData\Local\GitHubDesktop`, protected) {
		t.Fatalf("expected AppData\\Local\\GitHubDesktop to be skipped during walk")
	}
	if !IsProtectedDirForWalk(`C:\Users\maxip\AppData\Roaming`, protected) {
		t.Fatalf("expected AppData\\Roaming to be skipped during walk")
	}
	if IsDownloadOrTempPath(`C:\Users\maxip\OneDrive\Escritorio\Setups\GitHubDesktopSetup-x64.exe`) {
		t.Fatalf("expected Setups folder on Desktop not to be treated as Downloads/Temp")
	}
	if !IsDownloadOrTempPath(`C:\Users\maxip\Downloads\VSCodeUserSetup-x64.exe`) {
		t.Fatalf("expected Downloads folder to be recognized")
	}
}
