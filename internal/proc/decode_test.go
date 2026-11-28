package proc

import (
	"testing"
)

func TestDecodeCarriageReturnProgress(t *testing.T) {
	d := &Decoder{}
	got := d.Push([]byte("\r0%\r50%\r100%\n"))
	want := []Decoded{
		{Text: "0%", ReplaceLast: false},
		{Text: "50%", ReplaceLast: true},
		{Text: "100%", ReplaceLast: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if line, ok := d.Finish(); ok {
		t.Errorf("finish returned %#v, want nothing", line)
	}
}

func TestDecodeCRLF(t *testing.T) {
	d := &Decoder{}
	got := d.Push([]byte("hello\r\nworld\n"))
	want := []Decoded{
		{Text: "hello"},
		{Text: "world"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestDecodeKeepsPartialLines(t *testing.T) {
	d := &Decoder{}
	if got := d.Push([]byte("down")); len(got) != 0 {
		t.Fatalf("partial read produced %#v", got)
	}
	got := d.Push([]byte("load 50%\r"))
	want := []Decoded{{Text: "download 50%", ReplaceLast: false}}
	if len(got) != 1 || got[0] != want[0] {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if got := d.Push([]byte("download 100%")); len(got) != 0 {
		t.Fatalf("partial read produced %#v", got)
	}
	last, ok := d.Finish()
	if !ok || last.Text != "download 100%" || !last.ReplaceLast {
		t.Fatalf("finish = %#v, %v", last, ok)
	}
}

func TestDecodeMultibyteAcrossReads(t *testing.T) {
	d := &Decoder{}
	text := []byte("中文输出\n")
	first := d.Push(text[:2])
	if len(first) != 0 {
		t.Fatalf("split rune produced %#v", first)
	}
	got := d.Push(text[2:])
	if len(got) != 1 || got[0].Text != "中文输出" {
		t.Fatalf("got %#v", got)
	}
}
