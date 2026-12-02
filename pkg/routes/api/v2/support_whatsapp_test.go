package apiv2

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestSupportWhatsAppQRImage(t *testing.T) {
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, image.NewGray(image.Rect(0, 0, 64, 64))); err != nil {
		t.Fatal(err)
	}
	base64PNG := base64.StdEncoding.EncodeToString(pngData.Bytes())
	valid := supportWhatsAppQRPrefix + base64PNG
	if got := supportWhatsAppQRImage(valid); got != valid {
		t.Fatal("expected the PNG data URL to be accepted")
	}
	if got := supportWhatsAppQRImage(base64PNG); got != valid {
		t.Fatal("expected raw provider base64 to be normalized as a PNG data URL")
	}

	for name, invalid := range map[string]string{
		"external URL":   "https://example.com/qr.png",
		"other media":    "data:image/svg+xml;base64," + base64PNG,
		"non-image":      supportWhatsAppQRPrefix + base64.StdEncoding.EncodeToString([]byte("whatsapp")),
		"truncated PNG":  supportWhatsAppQRPrefix + base64.StdEncoding.EncodeToString(pngData.Bytes()[:40]),
		"oversize input": strings.Repeat("A", 1<<20),
	} {
		t.Run(name, func(t *testing.T) {
			if supportWhatsAppQRImage(invalid) != "" {
				t.Fatal("expected the input to be rejected")
			}
		})
	}
}
