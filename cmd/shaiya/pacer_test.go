package main

import (
	"testing"
	"time"
)

func TestFramePacerKeepsTheSchedule(t *testing.T) {
	var p framePacer
	now := time.Unix(100, 0)
	if p.delay(now, 100) != 0 {
		t.Fatal("first frame waited")
	}
	if d := p.delay(now.Add(4*time.Millisecond), 100); d != 6*time.Millisecond {
		t.Fatal("short frame", d)
	}
	if d := p.delay(now.Add(50*time.Millisecond), 100); d != 0 {
		t.Fatal("late frame", d)
	}
	if p.delay(now, 0) != 0 {
		t.Fatal("unlimited waited")
	}
}
