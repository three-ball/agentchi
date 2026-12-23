package wm

import (
	"reflect"
	"testing"
)

func TestDetect(t *testing.T) {
	if Detect("") != None || Detect("/run/user/1000/sway-ipc.1000.123.sock") != Sway {
		t.Fatal("SWAYSOCK decides")
	}
}

func TestCommand(t *testing.T) {
	got := Command(Sway, 1680, 840)
	want := []string{"swaymsg", `[class="Agentchi"] move absolute position 1680 840`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if Command(None, 1, 2) != nil {
		t.Fatal("nothing to run without a compositor")
	}
}
