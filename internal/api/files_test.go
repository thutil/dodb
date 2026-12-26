package api

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

type mockDialogs struct {
	savePath string
	saveErr  error
}

func (m *mockDialogs) OpenFile(title string, filters []FileFilter) (string, error) {
	return "", nil
}

func (m *mockDialogs) SaveFile(title, suggestedName string) (string, error) {
	return m.savePath, m.saveErr
}

type mockWindow struct {
	printCalled bool
}

func (m *mockWindow) Print() error {
	m.printCalled = true
	return nil
}

func TestSaveTextFile_PlainText(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "test.sql")

	svc := New("test")
	svc.SetDialogs(&mockDialogs{savePath: outPath})

	got, err := svc.SaveTextFile("test.sql", "SELECT 1;")
	if err != nil {
		t.Fatalf("SaveTextFile error: %v", err)
	}
	if got == nil || *got != outPath {
		t.Errorf("got %v, want %q", got, outPath)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	if string(content) != "SELECT 1;" {
		t.Errorf("content = %q, want %q", string(content), "SELECT 1;")
	}
}

func TestSaveTextFile_Base64DataUrl(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "image.png")

	svc := New("test")
	svc.SetDialogs(&mockDialogs{savePath: outPath})

	rawBinary := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDRtestdata")
	b64 := base64.StdEncoding.EncodeToString(rawBinary)
	dataUrl := "data:image/png;base64," + b64

	got, err := svc.SaveTextFile("image.png", dataUrl)
	if err != nil {
		t.Fatalf("SaveTextFile error: %v", err)
	}
	if got == nil || *got != outPath {
		t.Errorf("got %v, want %q", got, outPath)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	if string(content) != string(rawBinary) {
		t.Errorf("decoded content mismatch: got %v, want %v", content, rawBinary)
	}
}

func TestSaveTextFile_Cancelled(t *testing.T) {
	svc := New("test")
	svc.SetDialogs(&mockDialogs{savePath: ""})

	got, err := svc.SaveTextFile("image.png", "data:image/png;base64,abc")
	if err != nil {
		t.Fatalf("SaveTextFile error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for cancelled dialog, got %v", got)
	}
}

func TestPrintWindow(t *testing.T) {
	svc := New("test")
	win := &mockWindow{}
	svc.SetWindow(win)

	handled, err := svc.PrintWindow()
	if err != nil {
		t.Fatalf("PrintWindow error: %v", err)
	}
	if !handled {
		t.Errorf("expected handled=true with a window installed")
	}
	if !win.printCalled {
		t.Errorf("expected Print to be called")
	}
}

func TestPrintWindowWithoutHost(t *testing.T) {
	svc := New("test")
	handled, err := svc.PrintWindow()
	if err != nil {
		t.Fatalf("PrintWindow error: %v", err)
	}
	if handled {
		t.Errorf("expected handled=false without a host window")
	}
}

type mockURLOpener struct{ opened []string }

func (m *mockURLOpener) OpenURL(url string) error {
	m.opened = append(m.opened, url)
	return nil
}

func TestOpenURL(t *testing.T) {
	const release = "https://github.com/thutil/dodb/releases/tag/v0.4.11"

	svc := New("test")
	if handled, err := svc.OpenURL(release); err != nil || handled {
		t.Errorf("without a host: got handled=%v err=%v, want false, nil", handled, err)
	}

	opener := &mockURLOpener{}
	svc.SetURLOpener(opener)
	if handled, err := svc.OpenURL(release); err != nil || !handled {
		t.Errorf("with a host: got handled=%v err=%v, want true, nil", handled, err)
	}
	if len(opener.opened) != 1 || opener.opened[0] != release {
		t.Errorf("opened %v, want [%s]", opener.opened, release)
	}

	for _, bad := range []string{
		"",
		"file:///etc/passwd",
		"http://github.com/thutil/dodb/releases",
		"https://github.com.evil.test/thutil/dodb/releases",
		"https://user@github.com/thutil/dodb/releases",
		"https://github.com/someone/else",
		"https://github.com/thutil/dodb/../../someone/else",
		"https://github.com/thutil/dodb/%2e%2e/%2e%2e/someone/else",
	} {
		if handled, err := svc.OpenURL(bad); err == nil || handled {
			t.Errorf("OpenURL(%q): got handled=%v err=%v, want an error", bad, handled, err)
		}
	}
	if len(opener.opened) != 1 {
		t.Errorf("a refused URL reached the host: %v", opener.opened)
	}
}
