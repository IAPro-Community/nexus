package release

import (
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstallerScriptSyntax(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Bash script syntax check requires unix shell")
	}

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("failed to determine repository root: %v", err)
	}

	scripts := []string{
		"install.sh",
		"uninstall.sh",
		"scripts/package-linux-beta.sh",
		"scripts/certify-live-mission.sh",
		"scripts/certify-live-soak.sh",
		"scripts/certify-release-lifecycle.sh",
		"scripts/smoke-providers.sh",
	}
	for _, s := range scripts {
		scriptPath := filepath.Join(root, s)
		if _, err := os.Stat(scriptPath); err != nil {
			t.Errorf("script %s not found: %v", s, err)
			continue
		}
		cmd := exec.Command("bash", "-n", scriptPath)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("bash syntax error in %s: %v\nOutput:\n%s", s, err, string(output))
		}
	}
}

func TestInstallerTrustRootMatchesCanonicalAndCI(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	keyBytes, err := os.ReadFile(filepath.Join(root, "UPDATE_PUBLIC_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	canonical := strings.TrimSpace(string(keyBytes))
	keyIDBytes, err := os.ReadFile(filepath.Join(root, "UPDATE_KEY_ID"))
	if err != nil {
		t.Fatal(err)
	}
	canonicalKeyID := strings.TrimSpace(string(keyIDBytes))
	if canonicalKeyID != "nexus-signing-key-2026-v2" {
		t.Fatalf("UPDATE_KEY_ID=%q does not match updater ProductionTrustRootKeyID", canonicalKeyID)
	}
	decoded, err := hex.DecodeString(canonical)
	if err != nil || len(decoded) != 32 {
		t.Fatalf("UPDATE_PUBLIC_KEY must contain one 32-byte Ed25519 public key in hex")
	}

	shBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	psBytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(shBytes), `NEXUS_PUBKEY="`+canonical+`"`) {
		t.Fatal("install.sh trust root does not match UPDATE_PUBLIC_KEY")
	}
	if !strings.Contains(string(psBytes), `$NexusPubKey = "`+canonical+`"`) {
		t.Fatal("install.ps1 trust root does not match UPDATE_PUBLIC_KEY")
	}
	if configured := strings.TrimSpace(os.Getenv("NEXUS_UPDATE_PUBLIC_KEY")); configured != "" && configured != canonical {
		t.Fatalf("CI/release NEXUS_UPDATE_PUBLIC_KEY=%s does not match checked-in UPDATE_PUBLIC_KEY=%s", configured, canonical)
	}
}

func TestInstallerArchiveNamingMatchesGoReleaser(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("failed to determine repository root: %v", err)
	}

	goreleaserBytes, err := os.ReadFile(filepath.Join(root, ".goreleaser.yaml"))
	if err != nil {
		t.Fatalf("failed to read .goreleaser.yaml: %v", err)
	}
	goreleaserContent := string(goreleaserBytes)

	installShBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatalf("failed to read install.sh: %v", err)
	}
	installSh := string(installShBytes)

	if !strings.Contains(installSh, `ARCHIVE_NAME="nexus_${OS_NAME}_${ARCH_NAME}.tar.gz"`) {
		t.Error("install.sh must construct the Nexus archive name")
	}

	for _, required := range []string{
		"- linux",
		"- amd64",
		"formats: [tar.gz]",
		"nfpms:",
	} {
		if !strings.Contains(goreleaserContent, required) {
			t.Errorf(".goreleaser.yaml missing Nexus v1 Linux release contract %q", required)
		}
	}
	for _, deferred := range []string{
		"- darwin",
		"- windows",
		"- arm64",
		"goos: windows",
		"formats: [zip]",
	} {
		if strings.Contains(goreleaserContent, deferred) {
			t.Errorf(".goreleaser.yaml must not publish deferred Nexus v1 target %q", deferred)
		}
	}
}

func TestInstallerDoesNotSilentlyInstallMaestro(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("failed to determine repository root: %v", err)
	}

	installShBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatalf("failed to read install.sh: %v", err)
	}
	installSh := string(installShBytes)

	installPs1Bytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatalf("failed to read install.ps1: %v", err)
	}
	installPs1 := string(installPs1Bytes)

	if !strings.Contains(installSh, "--with-maestro") {
		t.Error("install.sh must guard Maestro installation behind --with-maestro")
	}
	if !strings.Contains(installSh, `[ "$WITH_MAESTRO" = true ]`) {
		t.Error("install.sh must only execute Maestro installation when WITH_MAESTRO is true")
	}

	if !strings.Contains(installPs1, "WithMaestro") {
		t.Error("install.ps1 must declare WithMaestro parameter")
	}
	if !strings.Contains(installPs1, "if ($WithMaestro)") {
		t.Error("install.ps1 must only execute Maestro installation when $WithMaestro is true")
	}
}

func TestInstallersRequirePinnedArtifactsOrExplicitSourceBuild(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("failed to determine repository root: %v", err)
	}

	sh, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	ps, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	shText, psText := string(sh), string(ps)

	for _, forbidden := range []string{"releases/latest/download", "@latest", "git clone --depth 1 \"${GITHUB_URL}.git\""} {
		if strings.Contains(shText, forbidden) {
			t.Errorf("install.sh must not use mutable source/artifact reference %q", forbidden)
		}
	}
	for _, forbidden := range []string{"releases/latest/download", "@latest", "git clone --depth 1 \"$GithubUrl.git\""} {
		if strings.Contains(psText, forbidden) {
			t.Errorf("install.ps1 must not use mutable source/artifact reference %q", forbidden)
		}
	}

	for _, required := range []string{"--version=", "--build-from-source", "update-manifest.json", "update-manifest.sig", "sha256sum", "shasum -a 256", "resolve_latest_version", "--no-path", "NEXUS_RELEASE_REPO", "make build", "NEXUS_PUBKEY", "refusing unsigned install"} {
		if !strings.Contains(shText, required) {
			t.Errorf("install.sh missing pinned/digest guard %q", required)
		}
	}
	for _, forbidden := range []string{"Falling back to unsigned checksums.txt", "skipping signature verification", "skipping hash verification"} {
		if strings.Contains(shText, forbidden) {
			t.Errorf("install.sh must not weaken trust with %q", forbidden)
		}
	}
	for _, required := range []string{"-Version", "-BuildFromSource", "update-manifest.json", "update-manifest.sig", "Get-FileHash", "Resolve-LatestVersion", "NEXUS_RELEASE_REPO", "Build-NexusFromSource", "bun run --cwd web build", "go build", "Ensure-Bun", "NexusPubKey", "refusing unsigned"} {
		if !strings.Contains(psText, required) {
			t.Errorf("install.ps1 missing pinned/digest guard %q", required)
		}
	}
	for _, forbidden := range []string{"falling back to checksums.txt", "skipping signature verification", "skipping hash verification"} {
		if strings.Contains(psText, forbidden) {
			t.Errorf("install.ps1 must not weaken trust with %q", forbidden)
		}
	}
	for _, forbidden := range []string{"make is required for -BuildFromSource", "Building from source via make build"} {
		if strings.Contains(psText, forbidden) {
			t.Errorf("install.ps1 Windows source build must not require GNU Make: found %q", forbidden)
		}
	}
	for _, forbidden := range []string{"git clone --depth 1 --branch $SourceRef", "git clone --depth 1 --branch"} {
		if strings.Contains(psText, forbidden) {
			t.Errorf("install.ps1 -SourceRef must support commit SHAs, not only branch/tag clone syntax: found %q", forbidden)
		}
	}
	for _, required := range []string{"git -C $CloneDir fetch --depth 1 origin $SourceRef", "git -C $CloneDir checkout --detach FETCH_HEAD"} {
		if !strings.Contains(psText, required) {
			t.Errorf("install.ps1 -SourceRef missing exact-ref fetch contract %q", required)
		}
	}
	for _, required := range []string{"Ensure-GoCompiler", "winget", "GoLang.Go", "go.dev/dl"} {
		if !strings.Contains(psText, required) {
			t.Errorf("install.ps1 must install or explain the Go source-build dependency: missing %q", required)
		}
	}
}

func TestInstallerSupportsLatestIntegrityAndPathControls(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sh, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	ps, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	shText, psText := string(sh), string(ps)

	for _, required := range []string{
		`"$VERSION" = "latest"`,
		"api.github.com/repos",
		"signed update-manifest",
		"MAESTRO_EXIT=2",
		"nexus doctor",
		"append_path_rc",
		"--yes",
		"ensure_bun",
		"WebKitGTK",
		"--no-path",
		"NEXUS_RELEASE_REPO",
	} {
		if !strings.Contains(shText, required) {
			t.Errorf("install.sh missing contract element %q", required)
		}
	}
	for _, required := range []string{
		`Version -eq "latest"`,
		"api.github.com/repos",
		"signed update manifest",
		"MaestroExit = 2",
		"nexus doctor",
		"Ensure-WebView2",
		"Ensure-Bun",
		"Build-NexusFromSource",
		"NEXUS_RELEASE_REPO",
	} {
		if !strings.Contains(psText, required) {
			t.Errorf("install.ps1 missing contract element %q", required)
		}
	}
}

func TestInstallersSupportExplicitTargetsAndMacOSDesktopZip(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	shBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	psBytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	sh, ps := string(shBytes), string(psBytes)

	for _, required := range []string{
		"--install-dir=",
		"NEXUS_INSTALL_DIR",
		"NEXUS_RELEASE_BASE_URL",
		"binary version mismatch",
		`*.zip)`,
		`ditto -x -k`,
		`-name '*.app'`,
		`applications_dir="${HOME}/Applications"`,
	} {
		if !strings.Contains(sh, required) {
			t.Errorf("install.sh missing explicit-target/macOS desktop contract %q", required)
		}
	}
	for _, required := range []string{
		`[string]$InstallDir = $env:NEXUS_INSTALL_DIR`,
		`[System.IO.Path]::GetFullPath($InstallDir)`,
		`NEXUS_RELEASE_BASE_URL`,
		`binary version mismatch`,
	} {
		if !strings.Contains(ps, required) {
			t.Errorf("install.ps1 missing explicit install target contract %q", required)
		}
	}
}

func TestInstallerDesktopArchitectureMatrixDoesNotBreakCLI(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	shBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	psBytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	sh, ps := string(shBytes), string(psBytes)

	for _, required := range []string{
		"DESKTOP_SUPPORTED=false",
		"Linux_x86_64|Darwin_arm64",
		"Native Desktop is not published/certified",
		"[ \"$DESKTOP_SUPPORTED\" = true ]",
	} {
		if !strings.Contains(sh, required) {
			t.Errorf("install.sh missing truthful Desktop architecture guard %q", required)
		}
	}
	for _, required := range []string{
		"$Arch -ne \"x86_64\"",
		"$Arch -eq \"x86_64\"",
		"Native Desktop is not published/certified",
	} {
		if !strings.Contains(ps, required) {
			t.Errorf("install.ps1 missing truthful Desktop architecture guard %q", required)
		}
	}
}

func TestInstallersRequireSignedManifestForDesktop(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	shBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	psBytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	sh, ps := string(shBytes), string(psBytes)

	for _, forbidden := range []string{
		"DESKTOP_CHECKSUMS_URL",
		"DesktopChecksumsUrl",
		"desktop-checksums.txt\"",
		"/desktop-checksums.txt",
	} {
		if strings.Contains(sh, forbidden) {
			t.Errorf("install.sh must not trust unsigned desktop checksum sidecars: found %q", forbidden)
		}
		if strings.Contains(ps, forbidden) {
			t.Errorf("install.ps1 must not trust unsigned desktop checksum sidecars: found %q", forbidden)
		}
	}
	for _, required := range []string{
		`download_and_verify_archive "$DESKTOP_ARCHIVE_NAME"`,
		"refusing unsigned desktop-checksums.txt fallback",
		"missing from signed update-manifest",
	} {
		if !strings.Contains(sh+ps, required) {
			t.Errorf("installers missing signed-desktop guard %q", required)
		}
	}
}

func TestCIDesktopJobsFailClosedWithoutUpdatePublicKey(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	ciBytes, err := os.ReadFile(filepath.Join(root, ".github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	ci := string(ciBytes)
	if strings.Contains(ci, "ProductionTrustRootHex=${NEXUS_UPDATE_PUBLIC_KEY:-}") {
		t.Fatal("desktop CI must not default missing updater public key to empty")
	}
	// The Linux beta desktop job must refuse an empty trust root.
	if strings.Count(ci, `test -n "${NEXUS_UPDATE_PUBLIC_KEY}"`) < 1 {
		t.Fatal("Linux desktop CI must fail-closed when NEXUS_UPDATE_PUBLIC_KEY is empty")
	}
	if !strings.Contains(ci, "NEXUS_UPDATE_PUBLIC_KEY is required for desktop CI") {
		t.Fatal("desktop CI must document fail-closed updater key requirement")
	}
	if !strings.Contains(ci, "desktop-linux:") {
		t.Fatal("expected desktop-linux job in ci.yml")
	}
	linuxIdx := strings.Index(ci, "desktop-linux:")
	snapshotIdx := strings.Index(ci, "\n  snapshot:")
	if linuxIdx < 0 || snapshotIdx < 0 || snapshotIdx <= linuxIdx {
		t.Fatal("could not locate desktop-linux job block")
	}
	linuxBlock := ci[linuxIdx:snapshotIdx]
	if !strings.Contains(linuxBlock, `test -n "${NEXUS_UPDATE_PUBLIC_KEY}"`) {
		t.Fatal("desktop-linux job must fail-closed when NEXUS_UPDATE_PUBLIC_KEY is empty")
	}
}

func TestInstallersFailClosedWhenSignedManifestCannotBeVerified(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	shBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	psBytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	sh, ps := string(shBytes), string(psBytes)

	for _, forbidden := range []string{
		"skipping signature verification",
		"skipping verification",
		"no Ed25519 verification tool available, skipping",
		"falling back to unsigned checksums",
		"Warning: no checksum available, skipping hash verification",
	} {
		if strings.Contains(sh, forbidden) {
			t.Errorf("install.sh must not accept unverifiable releases: found %q", forbidden)
		}
		if strings.Contains(ps, forbidden) {
			t.Errorf("install.ps1 must not accept unverifiable releases: found %q", forbidden)
		}
	}

	for _, required := range []string{
		"return 1",
		"verify_manifest_signature",
		"update-manifest.sig",
		"throw \"Release manifest signature verification failed.\"",
	} {
		if !strings.Contains(sh+ps, required) {
			t.Errorf("installers missing fail-closed signature guard %q", required)
		}
	}
}

func TestPowerShellInstallerUsesNexusPathAndPreservesLegacyPath(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, required := range []string{
		`"Programs\IAPro Nexus"`,
		`"Programs\ai-cli"`,
		"leaving it untouched",
	} {
		if !strings.Contains(text, required) {
			t.Errorf("install.ps1 must preserve legacy compatibility while using Nexus branding: missing %q", required)
		}
	}
}

func TestPublicLicenseMetadataMatchesLicenseFile(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	license, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	// Git may check out text files with CRLF on Windows. Verify the
	// effective license text independently of the checkout line endings.
	licenseStr := strings.TrimSpace(strings.ReplaceAll(string(license), "\r\n", "\n"))
	if !strings.Contains(licenseStr, "Apache License\n                           Version 2.0, January 2004") {
		t.Fatalf("expected the effective LICENSE file to be Apache License 2.0, got %q", strings.SplitN(licenseStr, "\n", 2)[0])
	}

	// The relicensing to Apache-2.0 took effect on 2026-12-08 by owner decision
	// (canonical Apache text, same pattern as herdrdev/herdr). Every language
	// version must identify the effective license together with LICENSE, never
	// in isolation. PolyForm Strict remains valid historical context only.
	for _, name := range []string{"README.md", "README.en.md", "README.es.md"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if !strings.Contains(text, "Apache-2.0") {
			t.Errorf("%s must identify the effective Apache-2.0 license", name)
		}
		if strings.Contains(text, "PolyForm Strict 1.0.0](LICENSE)") || strings.Contains(text, "licença vigente:** [PolyForm") {
			t.Errorf("%s must no longer present PolyForm Strict as the effective license", name)
		}
		if strings.Contains(text, "MIT License") || strings.Contains(text, "Licencia MIT") || strings.Contains(text, "licença MIT") {
			t.Errorf("%s must not claim an MIT license", name)
		}
	}
	if !strings.Contains(licenseStr, "Copyright 2026 IAPro") {
		t.Fatal("LICENSE appendix must carry the project copyright notice")
	}

	// Distribution manifests must state the same license as LICENSE. They once
	// said "Proprietary" after the Apache-2.0 relicensing, which would ship
	// contradictory terms to package managers.
	for _, path := range []string{".goreleaser.yaml", "packaging/winget/IAPro.Nexus.yaml"} {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if !strings.HasPrefix(strings.ToLower(trimmed), "license:") {
				continue
			}
			if !strings.Contains(trimmed, "Apache-2.0") {
				t.Errorf("%s declares %q but LICENSE is Apache-2.0", path, trimmed)
			}
		}
	}
}

// TestReleaseBuildsStripLocalPaths guards distributed build privacy:
// every Go build that can reach beta users must pass -trimpath as a BUILD
// flag (never inside -ldflags, which the linker rejects) so build machine
// paths never embed in distributed artifacts.
func TestReleaseBuildsStripLocalPaths(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	goreleaser, err := os.ReadFile(filepath.Join(root, ".goreleaser.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goreleaser), "-trimpath") {
		t.Error(".goreleaser.yaml builds must pass -trimpath")
	}
	for _, line := range strings.Split(string(goreleaser), "\n") {
		if strings.Contains(line, "-trimpath") && strings.Contains(strings.ToLower(line), "ldflag") {
			t.Errorf(".goreleaser.yaml must not put -trimpath inside ldflags (linker rejects it): %q", strings.TrimSpace(line))
		}
	}
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(makefile), "\n") {
		if strings.Contains(line, "LDFLAGS=") && strings.Contains(line, "-trimpath") {
			t.Errorf("Makefile must pass -trimpath as a build flag, not inside LDFLAGS: %q", strings.TrimSpace(line))
		}
	}
	if !strings.Contains(string(makefile), "go build -trimpath") {
		t.Error("Makefile go builds must pass -trimpath")
	}
	makefileText := string(makefile)
	for _, target := range []string{"build-desktop-wails: web", "build-hud-wails: web"} {
		start := strings.Index(makefileText, target)
		if start < 0 {
			t.Errorf("Makefile missing %s target", strings.TrimSuffix(target, ": web"))
			continue
		}
		section := makefileText[start:]
		if end := strings.Index(section, "\n\n"); end >= 0 {
			section = section[:end]
		}
		if !strings.Contains(section, "go build -trimpath") {
			t.Errorf("%s must invoke go build with -trimpath", strings.TrimSuffix(target, ": web"))
		}
		if !strings.Contains(section, `-ldflags="$$LDFLAGS"`) {
			t.Errorf("%s must preserve shell LDFLAGS expansion with Make escaping", strings.TrimSuffix(target, ": web"))
		}
	}
	ci, err := os.ReadFile(filepath.Join(root, ".github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"go build -trimpath -o nexus", "go build -trimpath -v"} {
		if !strings.Contains(string(ci), cmd) {
			t.Errorf("ci.yml must build test binaries with %q", cmd)
		}
	}
	// The Linux V1 desktop job delegates to the Make target that carries
	// -trimpath into the Wails v3 direct Go build.
	if !strings.Contains(string(ci), "make build-desktop-wails") {
		t.Error("ci.yml Linux Wails build must use the trimpath-enabled Make target")
	}
}

func TestNativeReleaseChainIsFailClosed(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		return string(data)
	}
	ci := read(".github/workflows/ci.yml")
	release := read(".github/workflows/release.yml")
	nsis := read("packaging/windows/nexus.nsi")
	macUninstall := read("packaging/macos/uninstall.sh")

	for _, required := range []string{
		"environment: native-signing",
		"WINDOWS_SIGNING_PFX_BASE64",
		"signtool.exe",
		"makensis.exe",
		"Authenticode-sign",
		"APPLE_APP_CERT_P12_BASE64",
		"APPLE_INSTALLER_CERT_P12_BASE64",
		"xcrun notarytool submit",
		"xcrun stapler staple",
		"spctl --assess",
		"pkgbuild --root",
		"Smoke signed NSIS install and uninstall",
		"Smoke notarized PKG install and uninstall",
	} {
		if !strings.Contains(ci, required) {
			t.Errorf("native certification missing fail-closed contract %q", required)
		}
	}

	for _, required := range []string{
		"native-ci-run-id",
		"Windows native certification",
		"macOS arm64 native certification",
		"Seal native certification evidence",
		"nexus_Windows_x86_64.zip",
		"nexus-desktop_Windows_x86_64.zip",
		"nexus-hud_Windows_x86_64.zip",
		"nexus-setup-Windows_x86_64.exe",
		"nexus_Darwin_arm64.tar.gz",
		"nexus-desktop_Darwin_arm64.zip",
		"nexus-hud_Darwin_arm64.zip",
		"nexus-installer_Darwin_arm64.pkg",
		"'windows_amd64'",
		"'desktop_windows_amd64'",
		"'hud_windows_amd64'",
		"'windows_amd64_nsis'",
		"'darwin_arm64'",
		"'desktop_darwin_arm64'",
		"'hud_darwin_arm64'",
		"'darwin_arm64_pkg'",
	} {
		if !strings.Contains(release, required) {
			t.Errorf("release workflow missing native exact-SHA contract %q", required)
		}
	}

	for _, required := range []string{
		"Function un.RemoveFromUserPath",
		"Call un.RemoveFromUserPath",
		"QuietUninstallString",
		"File /nonfatal \"payload\\nexus-hud.exe\"",
		"Delete \"$INSTDIR\\nexus-hud.exe\"",
		"DeleteRegKey HKCU \"Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\IAPro Nexus\"",
	} {
		if !strings.Contains(nsis, required) {
			t.Errorf("NSIS lifecycle missing %q", required)
		}
	}
	for _, required := range []string{
		"rm -f /usr/local/bin/nexus",
		"rm -rf \"/Applications/IAPro Nexus.app\"",
		"rm -rf \"/Applications/IAPro Nexus HUD.app\"",
		"pkgutil --forget com.iapro.nexus",
		"User profiles and project data were preserved",
	} {
		if !strings.Contains(macUninstall, required) {
			t.Errorf("macOS uninstaller missing %q", required)
		}
	}
}

// TestStableChannelPointerMovesTag guards the release channel anchor. The
// stable channel release is created on top of the rolling channel-stable tag,
// so the tag has to move to the certified SHA first; otherwise the published
// channel keeps resolving to whatever historical commit the tag held.
func TestStableChannelPointerMovesTag(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".github/workflows/release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	release := string(data)

	start := strings.Index(release, "Publish stable channel pointer")
	if start < 0 {
		t.Fatal("release workflow lost the stable channel pointer step")
	}
	var step strings.Builder
	for _, line := range strings.Split(release[start:], "\n")[1:] {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, " ") {
			break
		}
		step.WriteString(line + "\n")
	}
	section := step.String()

	move := strings.Index(section, `refs/tags/${TAG}`)
	publish := strings.Index(section, `gh release create "$TAG"`)
	if move < 0 {
		t.Fatal("stable channel pointer must move refs/tags/channel-stable to the release SHA")
	}
	if publish < 0 {
		t.Fatal("stable channel pointer lost its gh release create call")
	}
	if move > publish {
		t.Error("stable channel pointer must move the tag before creating the release that is anchored to it")
	}
	if !strings.Contains(section, "-F force=true") {
		t.Error("moving the rolling channel tag requires force=true")
	}
}

func TestRequiredNativeReleasePolicy(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	ciBytes, err := os.ReadFile(filepath.Join(root, ".github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	releaseBytes, err := os.ReadFile(filepath.Join(root, ".github/workflows/release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	ci, release := string(ciBytes), string(releaseBytes)

	for _, required := range []string{
		"native_platform:",
		"inputs.native_platform == 'windows'",
		"inputs.native_platform == 'macos'",
		"inputs.native_platform == 'all'",
	} {
		if !strings.Contains(ci, required) {
			t.Errorf("ci.yml missing staged native certification contract %q", required)
		}
	}

	// CI can certify one platform at a time. Publication requires both on
	// the same SHA for every version, including prereleases. The only
	// exception is the owner decision that v1.1.0 ships for Linux alone.
	exception := "if [ \"$RELEASE_VERSION\" = \"v1.1.0\" ]; then\n            native_policy=linux-only-v1.1.0\n          fi"
	if strings.Count(release, "native_policy=") != 2 || !strings.Contains(release, exception) {
		t.Error("only v1.1.0 may skip native certification")
	}
	if strings.Contains(release, "NEXUS_NATIVE_CERT_POLICY") {
		t.Error("a repository variable must not skip native certification")
	}
	if _, err := os.Stat(filepath.Join(root, "docs/release-approvals/LINUX-ONLY-V1.1.0-20261231.md")); err != nil {
		t.Errorf("Linux-only exception has no owner record: %v", err)
	}
	for _, required := range []string{
		"native_policy=all",
		"native_required=('Windows native certification' 'macOS arm64 native certification' 'Seal native certification evidence')",
		`gh run list --workflow ci.yml --commit "$SHA" --event workflow_dispatch`,
		`test -n "$native_run_id" || {`,
		`NATIVE_CI_RUN_ID: ${{ needs.same-sha-gate.outputs.native-ci-run-id }}`,
		`gh run download "$NATIVE_CI_RUN_ID" --name "native-windows-${GITHUB_SHA}"`,
		`gh run download "$NATIVE_CI_RUN_ID" --name "native-macos-${GITHUB_SHA}"`,
		"'hud_linux_amd64'",
		"'hud_windows_amd64'",
		"'hud_darwin_arm64'",
		"'windows_amd64_nsis'",
		"'darwin_arm64_pkg'",
		`--source-sha "$GITHUB_SHA"`,
		`for expected in "${native_required[@]}"; do`,
		"manifest.get('source_sha')",
	} {
		if !strings.Contains(release, required) {
			t.Errorf("release.yml missing mandatory platform policy %q", required)
		}
	}
}

func TestWindowsInstallerAssetNameMatchesNSIS(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	ps, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	nsi, err := os.ReadFile(filepath.Join(root, "packaging/windows/nexus.nsi"))
	if err != nil {
		t.Fatal(err)
	}
	const asset = "nexus-setup-Windows_x86_64.exe"
	if !strings.Contains(string(ps), asset) {
		t.Fatalf("install.ps1 must use canonical NSIS asset %s", asset)
	}
	if !strings.Contains(string(nsi), "OutFile \""+asset+"\"") {
		t.Fatalf("NSIS OutFile must match installer asset %s", asset)
	}
}

func TestNSISPathManagementUsesCompleteSegmentsAndPreservesRegistryType(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	nsiBytes, err := os.ReadFile(filepath.Join(root, "packaging/windows/nexus.nsi"))
	if err != nil {
		t.Fatal(err)
	}
	helperBytes, err := os.ReadFile(filepath.Join(root, "packaging/windows/nexus-user-path.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	nsi, helper := string(nsiBytes), string(helperBytes)
	for _, required := range []string{
		"Function AddToUserPath", "Function un.RemoveFromUserPath",
		"OwnedUserPathEntry", "nexus-user-path.ps1",
	} {
		if !strings.Contains(nsi, required) {
			t.Errorf("NSIS PATH management missing %q", required)
		}
	}
	for _, forbidden := range []string{"ReadRegStr $0 HKCU \"Environment\" \"Path\"", "Call StrStr", "Call un.StrStr"} {
		if strings.Contains(nsi, forbidden) {
			t.Errorf("unsafe NSIS PATH access %q", forbidden)
		}
	}
	for _, required := range []string{
		"DoNotExpandEnvironmentNames", "RegistryValueKind]::ExpandString",
		"RegistryValueKind]::String", "OwnedUserPathEntry",
		"$matches.Count -ne 0", "$matches.Count -ne 1",
		"$raw + ';' + $dir", "$remaining -join ';'",
	} {
		if !strings.Contains(helper, required) {
			t.Errorf("PATH helper missing complete-segment/type-preserving contract %q", required)
		}
	}
}

func TestInstallersRequireExactSignedArtifactAndVersionMatch(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"install.ps1", "install.sh"} {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		script := string(data)
		if path == "install.sh" {
			if !strings.Contains(script, "if k == key:") {
				t.Errorf("%s must resolve normalized artifact keys exactly", path)
			}
			if !strings.Contains(script, "if url == want or url.endswith('/' + want):") {
				t.Errorf("%s must match complete artifact filenames in signed URLs", path)
			}
		} else {
			if !strings.Contains(script, "[string]::Equals($Artifact.Name, $Key, [StringComparison]::OrdinalIgnoreCase)") {
				t.Errorf("%s must resolve normalized artifact keys exactly", path)
			}
			if !strings.Contains(script, "$UrlPath.EndsWith(\"/$ArtifactName\", [StringComparison]::OrdinalIgnoreCase)") {
				t.Errorf("%s must match complete artifact filenames in signed URLs", path)
			}
			for _, fuzzyMatch := range []string{"key in k", "k in key"} {
				if strings.Contains(script, fuzzyMatch) {
					t.Errorf("%s must not use fuzzy artifact key matching %q", path, fuzzyMatch)
				}
			}
			if strings.Contains(script, "url.endswith(want)") {
				t.Errorf("%s must not match artifact URL filenames by partial suffix", path)
			}
		}
	}

	psBytes, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	powershell := string(psBytes)
	for _, required := range []string{
		"ReleaseTag = if ($IsPrerelease) { 'channel-beta' } else { \"v$Version\" }",
		"ManifestChannel = if ($IsPrerelease) { 'beta' } else { 'stable' }",
		"Assert-NexusManifestMatchesRequestedRelease",
		"Test-NexusArtifactSha256 -Expected $Expected -Actual $Actual",
	} {
		if !strings.Contains(powershell, required) {
			t.Errorf("install.ps1 missing exact signed beta/version guard %q", required)
		}
	}

	shBytes, err := os.ReadFile(filepath.Join(root, "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	shell := string(shBytes)
	for _, required := range []string{
		"release_tag=\"channel-beta\"",
		"expected_channel=\"beta\"",
		"actual_version != expected_version or actual_channel != expected_channel",
	} {
		if !strings.Contains(shell, required) {
			t.Errorf("install.sh missing exact signed beta/version guard %q", required)
		}
	}
}

func TestNSISDesktopShortcutOwnershipAndPreservation(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	nsiBytes, err := os.ReadFile(filepath.Join(root, "packaging/windows/nexus.nsi"))
	if err != nil {
		t.Fatal(err)
	}
	nsi := string(nsiBytes)

	for _, required := range []string{
		`IfFileExists "$DESKTOP\IAPro Nexus.lnk"`,
		`WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "CreatedDesktopShortcut" 1`,
		`ReadRegDWORD $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "CreatedDesktopShortcut"`,
		`skipDeleteDesktopShortcut`,
	} {
		if !strings.Contains(nsi, required) {
			t.Errorf("nexus.nsi missing desktop shortcut ownership/preservation contract %q", required)
		}
	}

	lines := strings.Split(nsi, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "RMDir /r") {
			t.Errorf("Line %d: NSIS uninstaller must not use recursive RMDir /r to preserve user files", i+1)
		}
		if trimmed == `Delete "$DESKTOP\IAPro Nexus.lnk"` {
			prev := ""
			for j := i - 1; j >= 0 && j >= i-5; j-- {
				prev += strings.TrimSpace(lines[j]) + " "
			}
			if !strings.Contains(prev, "CreatedDesktopShortcut") {
				t.Errorf("Line %d: Delete \"$DESKTOP\\IAPro Nexus.lnk\" must not be unconditional without CreatedDesktopShortcut verification", i+1)
			}
		}
	}
}

func TestNSISUsesOwnershipBeforeRemovingPayload(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "packaging", "windows", "nexus.nsi"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(raw)
	for _, text := range []string{
		`!insertmacro GuardInstallFile "Uninstall.exe" "Uninstaller"`,
		`!insertmacro CheckOwnedFile "nexus-hud.exe" "Hud" skipHud`,
		`!insertmacro CheckOwnedFile ".nexus-nsis" "Marker" rejectUninstall`,
		`IfFileExists "$INSTDIR\.nexus-owned-files.json" rejectPowerShellDirectory`,
		`IfFileExists "$INSTDIR\.nexus-owned-files.json" rejectUninstall`,
		`FileOwnershipVersion`,
		`StrCmpS $9 "$INSTDIR" 0 doneRemove`,
	} {
		if !strings.Contains(script, text) {
			t.Errorf("missing ownership guard %q", text)
		}
	}
	guard := strings.Index(script, `!insertmacro GuardInstallFile "Uninstall.exe"`)
	write := strings.Index(script, `File "payload\nexus.exe"`)
	if guard < 0 || write < 0 || guard >= write {
		t.Fatal("check for an unrelated uninstaller must run before any payload is copied")
	}
}

func TestDocsDeploymentRequiresExplicitManualInput(t *testing.T) {
	for path, required := range map[string][]string{
		"ci.yml":        {"publish_docs:", "github.event_name == 'workflow_dispatch' && inputs.publish_docs && github.ref == 'refs/heads/release/v1.0.0'", "uses: ./.github/workflows/docs-site.yml"},
		"docs-site.yml": {"workflow_call:", "if: github.event_name == 'workflow_dispatch' && inputs.publish_docs && github.ref == 'refs/heads/release/v1.0.0'", "run: npm run check:docs", "run: npm audit --audit-level=high"},
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", path))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range required {
			if !strings.Contains(string(data), want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
	}
}
