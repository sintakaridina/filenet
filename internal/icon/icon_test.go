package icon

import "testing"

func TestPNGNotEmpty(t *testing.T) {
	if len(PNG()) == 0 {
		t.Fatal("png icon is empty")
	}
}

func TestICONNotEmpty(t *testing.T) {
	if len(ICO()) == 0 {
		t.Fatal("ico icon is empty")
	}
	if len(ICO()) < 100 {
		t.Fatal("ico icon too small")
	}
}
