package proc

import (
	"reflect"
	"testing"
)

const netstatSample = `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       1000
  TCP    0.0.0.0:8188           0.0.0.0:0              LISTENING       4321
  TCP    [::]:8188              [::]:0                 LISTENING       4321
  TCP    127.0.0.1:8188         127.0.0.1:52000        ESTABLISHED     9999
  TCP    0.0.0.0:81880          0.0.0.0:0              LISTENING       7777
`

func TestParseNetstat(t *testing.T) {
	got := parseNetstat(netstatSample, 8188)
	want := []int{4321}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseNetstat = %v, want %v", got, want)
	}
}

func TestParseNetstatNoListeners(t *testing.T) {
	if got := parseNetstat(netstatSample, 1234); len(got) != 0 {
		t.Fatalf("parseNetstat = %v, want none", got)
	}
}

func TestParsePIDList(t *testing.T) {
	got := parsePIDList("4321\n4321 7777\n")
	want := []int{4321, 7777}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parsePIDList = %v, want %v", got, want)
	}
}
