package langext

import (
	"bytes"
	"testing"
)

func TestPatchJson(t *testing.T) {
	v, err := PatchJson(`{"a":1,"b":"x"}`, "b", "y")
	if err != nil || v != `{"a":1,"b":"y"}` {
		t.Errorf("unexpected result: %q, %v", v, err)
	}

	v, err = PatchRemJson(`{"a":1,"b":"x"}`, "b")
	if err != nil || v != `{"a":1}` {
		t.Errorf("unexpected result: %q, %v", v, err)
	}

	if _, err = PatchJson(`[]`, "a", 1); err == nil {
		t.Error("expected an error for a non-object payload")
	}
}

func TestFormatBytes(t *testing.T) {
	for in, expected := range map[int64]string{0: "0 B", 1023: "1023 B", 1024: "1.0 KiB", 1536: "1.5 KiB", 5 << 20: "5.0 MiB"} {
		if v := FormatBytes(in); v != expected {
			t.Errorf("FormatBytes(%d): expected %q but got %q", in, expected, v)
		}
	}
}

func TestStrPad(t *testing.T) {
	if v := StrPadRight("ab", " ", 4); v != "ab  " {
		t.Errorf("unexpected result: %q", v)
	}
	if v := StrRunePadRight("äö", "-", 4); v != "äö--" {
		t.Errorf("unexpected result: %q", v)
	}
	if v := StrRunePadRight("abcd", " ", 2); v != "abcd" {
		t.Errorf("unexpected result: %q", v)
	}
}

func TestIndent(t *testing.T) {
	if v := Indent("a\nb", "  "); v != "  a\n  b" {
		t.Errorf("unexpected result: %q", v)
	}
	if v := Indent("a\nb\n", "  "); v != "  a\n  b\n" {
		t.Errorf("unexpected result: %q", v)
	}
}

func TestBytesXOR(t *testing.T) {
	v, err := BytesXOR([]byte{0xF0, 0x01}, []byte{0xFF, 0x01})
	if err != nil || !bytes.Equal(v, []byte{0x0F, 0x00}) {
		t.Errorf("unexpected result: %v, %v", v, err)
	}
	if _, err = BytesXOR([]byte{1}, []byte{1, 2}); err == nil {
		t.Error("expected an error for different lengths")
	}
}

func TestNumToStringOpt(t *testing.T) {
	if v := NumToStringOpt(Ptr(int64(3600)), ""); v != "3600" {
		t.Errorf("unexpected result: %q", v)
	}
	if v := NumToStringOpt[int64](nil, "N/A"); v != "N/A" {
		t.Errorf("unexpected result: %q", v)
	}
}
