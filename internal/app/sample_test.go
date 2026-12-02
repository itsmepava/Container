package app

import (
	"bytes"
	"testing"
	"time"
)

func TestSampleDoc(t *testing.T) {
	a := &App{Now: time.Now}
	a.Cfg.DevMode = true
	data, ct, name, err := a.SampleDoc("br_certificate")
	if err != nil || ct != "application/pdf" || name != "sample-br_certificate.pdf" || !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("sample: %v %s %s %d bytes", err, ct, name, len(data))
	}
	a.Cfg.DevMode = false
	if _, _, _, err := a.SampleDoc("br_certificate"); err == nil {
		t.Fatal("sample allowed outside demo mode")
	}
}
