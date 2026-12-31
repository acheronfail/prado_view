package updater

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestInstallAndRollback(t *testing.T) {
	for _, platform := range []string{"linux", "windows", "darwin"} {
		for _, fail := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/fail=%t", platform, fail), func(t *testing.T) {
				l := packageLayout(platform, "amd64")
				dir := t.TempDir()
				s := Stage{filepath.Join(dir, stageName), l}
				write(t, filepath.Join(dir, "user.txt"), []byte("untouched"))
				old := []string{l.executable}
				next := []string{l.executable}
				switch platform {
				case "windows", "linux":
					old = append(old, "PradoView-NOTICES.txt")
					next = append(next, "PradoView-NOTICES.txt")
				case "darwin":
					old = append(old, "PradoView.app/Contents/Resources/old.txt")
					next = append(next, "PradoView.app/Contents/Frameworks/new.txt")
				}
				for _, name := range old {
					write(t, filepath.Join(dir, name), []byte("old"))
				}
				for _, name := range next {
					write(t, filepath.Join(s.dir, name), []byte("new"))
				}
				verify := func(files []string, value string) {
					t.Helper()
					for _, name := range files {
						if got := string(read(t, filepath.Join(dir, name))); got != value {
							t.Fatalf("%s=%s, expected %s", name, got, value)
						}
					}
				}
				failure := errors.New("failed to start")
				err := s.install(func() error {
					verify(next, "new")
					if platform == "darwin" {
						absent(t, filepath.Join(dir, old[len(old)-1]))
					}
					if fail {
						return failure
					}
					return nil
				})
				if fail {
					if !errors.Is(err, failure) {
						t.Fatalf("unexpected %v", err)
					}
					verify(old, "old")
					if platform == "darwin" {
						absent(t, filepath.Join(dir, next[len(next)-1]))
					}
				} else {
					must(t, err)
					verify(next, "new")
				}
				verify([]string{"user.txt"}, "untouched")
				absent(t, filepath.Join(s.dir, "old"))
			})
		}
	}
}

func TestPartialInstallFailure(t *testing.T) {
	l := packageLayout("windows", "amd64")
	dir := t.TempDir()
	s := Stage{filepath.Join(dir, stageName), l}
	for _, name := range l.files[:2] {
		write(t, filepath.Join(dir, name), []byte("old"))
	}
	write(t, filepath.Join(s.dir, l.executable), []byte("new"))
	if err := s.install(func() error { t.Fatal("launched incomplete update"); return nil }); err == nil {
		t.Fatal("missing notice went unnoticed")
	}
	for _, name := range l.files[:2] {
		if string(read(t, filepath.Join(dir, name))) != "old" {
			t.Fatal("partial replacement")
		}
	}
}

// Re-execute the test binary under the packaged name so the real helper,
// pipes, file locks, shutdown order and relaunch run on the host OS.
func TestMain(m *testing.M) {
	dir := os.Getenv("PRADOVIEW_TEST_INSTALL")
	// Launch Services starts a fresh process without the parent's test environment.
	if runtime.GOOS == "darwin" && len(os.Args) == 2 && (os.Args[1] == RestartFlag || os.Args[1] == FailedFlag) {
		exe, _ := os.Executable()
		dir, _ = packageLayout("darwin", runtime.GOARCH).directory(exe)
	}
	if dir != "" && len(os.Args) == 2 {
		switch os.Args[1] {
		case "--test-parent":
			var stage *Stage
			if runtime.GOOS == "darwin" {
				// A Developer ID is unavailable to ordinary tests. The fixture is
				// staged directly for this test of the bundle swap.
				stage = &Stage{filepath.Join(dir, stageName), packageLayout("darwin", runtime.GOARCH)}
			} else {
				r, err := check(context.Background(), os.Getenv("PRADOVIEW_TEST_FEED"), os.Getenv("PRADOVIEW_TEST_PUB"), "1.0.0", runtime.GOOS+"-"+runtime.GOARCH)
				if err != nil {
					panic(err)
				}
				stage, err = r.Prepare(context.Background(), nil)
				if err != nil {
					panic(err)
				}
			}
			finish, err := stage.Start()
			if err != nil {
				panic(err)
			}
			finish(true)
			os.Exit(0)
		case ApplyFlag:
			if err := Apply(); err != nil {
				os.Exit(2)
			}
			os.Exit(0)
		case RestartFlag, FailedFlag:
			if _, err := os.Stat(filepath.Join(dir, "crash")); os.Args[1] == RestartFlag && err == nil {
				os.Exit(3)
			}
			Started(os.Args[1] == RestartFlag)
			if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
				waitForCleanup(dir)
			}
			if err := os.WriteFile(filepath.Join(dir, "result"), []byte(os.Args[1]), 0600); err != nil {
				panic(err)
			}
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

func waitForCleanup(dir string) {
	for i := 0; i < 300; i++ {
		if _, err := os.Stat(filepath.Join(dir, stageName)); os.IsNotExist(err) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestNativeRestart(t *testing.T) {
	if _, ok := targets[runtime.GOOS+"-"+runtime.GOARCH]; !ok {
		t.Skip("no release target")
	}
	self, err := os.Executable()
	must(t, err)
	original := read(t, self)
	l := packageLayout(runtime.GOOS, runtime.GOARCH)
	files := map[string][]byte{l.executable: original}
	if runtime.GOOS != "darwin" {
		files["PradoView-NOTICES.txt"] = []byte("replacement")
	}
	f := newFeed(t, archive(t, files))
	for _, crash := range []bool{false, true} {
		t.Run(fmt.Sprintf("crash=%t", crash), func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "PradoView test ü")
			target := filepath.Join(dir, l.executable)
			write(t, target, original)
			if runtime.GOOS != "darwin" {
				write(t, filepath.Join(dir, "PradoView-NOTICES.txt"), []byte("original"))
			}
			if runtime.GOOS == "darwin" {
				write(t, filepath.Join(dir, stageName, l.executable), original)
				write(t, filepath.Join(dir, stageName, "PradoView.app/Contents/Resources/new"), []byte("new"))
				for _, root := range []string{dir, filepath.Join(dir, stageName)} {
					write(t, filepath.Join(root, "PradoView.app/Contents/Info.plist"), []byte(`<plist version="1.0"><dict>
						<key>CFBundleIdentifier</key><string>fail.acheron.pradoview.restart-test</string>
						<key>CFBundleExecutable</key><string>PradoView</string>
						<key>CFBundlePackageType</key><string>APPL</string>
						<key>LSBackgroundOnly</key><true/>
					</dict></plist>`))
				}
			}
			cmd := exec.Command(target, "--test-parent")
			cmd.Env = append(os.Environ(), "PRADOVIEW_TEST_INSTALL="+dir, "PRADOVIEW_TEST_FEED="+f.base, "PRADOVIEW_TEST_PUB="+f.key)
			want := RestartFlag
			if crash {
				write(t, filepath.Join(dir, "crash"), nil)
				want = FailedFlag
			}
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("parent: %v %s", err, out)
			}
			waitForCleanup(dir)
			for i := 0; i < 100; i++ {
				if b, err := os.ReadFile(filepath.Join(dir, "result")); err == nil && string(b) == want {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			absent(t, filepath.Join(dir, stageName))
			if got := string(read(t, filepath.Join(dir, "result"))); got != want {
				t.Fatalf("restarted with %q, want %q", got, want)
			}
			if !bytes.Equal(read(t, target), original) {
				t.Fatal("executable corrupted")
			}
			if runtime.GOOS != "darwin" {
				if got := string(read(t, filepath.Join(dir, "PradoView-NOTICES.txt"))); (got == "original") != crash {
					t.Fatalf("wrong notice %q", got)
				}
			}
			if runtime.GOOS == "darwin" {
				_, err := os.Stat(filepath.Join(dir, "PradoView.app/Contents/Resources/new"))
				if (err == nil) == crash {
					t.Fatalf("wrong bundle: %v", err)
				}
			}
		})
	}
}

func TestHelperRefusesUnstaged(t *testing.T) {
	if err := Apply(); err == nil {
		t.Fatal("accepted untrusted install path")
	}
	l := packageLayout("darwin", "arm64")
	if _, err := l.directory(filepath.Join(t.TempDir(), "AppTranslocation", "install", l.executable)); runtime.GOOS != "windows" && err == nil {
		t.Fatal("accepted translocated app")
	}
	if readSignal(strings.NewReader("")) || readSignal(strings.NewReader("0")) {
		t.Fatal("invalid startup acknowledgement")
	}
}
