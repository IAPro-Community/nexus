package browsercontrol

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestInspectRejectsEmptyOrOversizedSelectorBeforeCDP(t *testing.T) {
	s := &Session{}
	for _, selector := range []string{"", "   ", string(bytes.Repeat([]byte{'a'}, 2049))} {
		if _, err := s.Inspect(context.Background(), selector); err == nil {
			t.Fatalf("Inspect(%d bytes) accepted invalid selector", len(selector))
		}
	}
}

// inspectPage opens a page in a real Chromium, for machines that ask for it.
func inspectPage(t *testing.T, page string) (*Session, context.Context) {
	t.Helper()
	if os.Getenv("NEXUS_BROWSER_INTEGRATION") != "1" {
		t.Skip("set NEXUS_BROWSER_INTEGRATION=1 for real Chromium design-inspect test")
	}
	if _, err := chromeExecutable(); err != nil {
		t.Skipf("no Chromium available: %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(server.Close)
	m := NewManager()
	t.Cleanup(m.Shutdown)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	info, err := m.Create(ctx, "design-inspect-test", server.URL)
	if err != nil {
		t.Fatalf("create Chromium: %v", err)
	}
	session, ok := m.Get(info.ID)
	if !ok {
		t.Fatal("created browser session missing")
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if _, err = session.Snapshot(ctx); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return session, ctx
}

func TestChromiumDesignInspectOptional(t *testing.T) {
	session, ctx := inspectPage(t, `<html><body><section id="card" style="width:240px;height:120px;padding:8px;background:#eee"><h1>Welcome person@example.test</h1><input type="email" value="secret@example.test"><button id="target">Inspect me</button></section></body></html>`)
	inspection, err := session.Inspect(ctx, "#card")
	if err != nil {
		t.Fatalf("inspect element: %v", err)
	}
	if !inspection.MaskingApplied || inspection.Tag != "section" || inspection.ComputedStyles["width"] != "240px" {
		t.Fatalf("unexpected design inspection: %#v", inspection)
	}
	if !strings.Contains(inspection.Text, "[REDACTED_EMAIL]") || strings.Contains(inspection.Text, "person@example.test") {
		t.Fatalf("text was not sanitized: %q", inspection.Text)
	}
	if len(inspection.CropJPEG) < 100 || !bytes.HasPrefix(inspection.CropJPEG, []byte{0xff, 0xd8}) {
		t.Fatalf("expected a JPEG element crop, got %d bytes", len(inspection.CropJPEG))
	}
}

// The crop and its masks are measured on the screen, so an element that had to be
// scrolled into view must still be the one captured, with its field covered.
func TestChromiumDesignInspectBelowTheFoldOptional(t *testing.T) {
	session, ctx := inspectPage(t, `<html><body style="margin:0;background:#00f"><div style="height:2000px"></div>`+
		`<section id="card" style="position:relative;width:400px;height:200px;background:#f00">`+
		`<input type="email" value="secret@example.test" style="position:absolute;left:20px;top:20px;width:200px;height:40px;border:0;background:#fff">`+
		`</section><div style="height:2000px"></div></body></html>`)
	inspection, err := session.Inspect(ctx, "#card")
	if err != nil {
		t.Fatalf("inspect element: %v", err)
	}
	crop, err := jpeg.Decode(bytes.NewReader(inspection.CropJPEG))
	if err != nil {
		t.Fatal(err)
	}
	element := color.RGBAModel.Convert(crop.At(300, 150)).(color.RGBA)
	if element.R < 200 || element.G > 60 || element.B > 60 {
		t.Fatalf("the crop is not the selected element: %+v", element)
	}
	field := color.RGBAModel.Convert(crop.At(120, 40)).(color.RGBA)
	if field.R > 60 || field.G > 60 || field.B > 70 {
		t.Fatalf("the field inside the crop is not covered: %+v", field)
	}
}

func TestMaskDesignCropOpaqueMasksSensitiveRect(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 20, 20))
	draw.Draw(base, base.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, base, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	clean, err := maskDesignCrop(encoded.Bytes(), viewportRect{X: 10, Y: 10, Width: 20, Height: 20}, []viewportRect{{X: 15, Y: 15, Width: 8, Height: 8}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(clean))
	if err != nil {
		t.Fatal(err)
	}
	masked := color.RGBAModel.Convert(decoded.At(8, 8)).(color.RGBA)
	if masked.R > 90 || masked.G > 100 || masked.B > 110 {
		t.Fatalf("sensitive pixel not obscured: %+v", masked)
	}
	clear := color.RGBAModel.Convert(decoded.At(1, 1)).(color.RGBA)
	if clear.R < 220 || clear.G < 220 || clear.B < 220 {
		t.Fatalf("unmasked pixels were changed: %+v", clear)
	}
}
