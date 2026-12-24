//go:build windows

package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestAcquireNamedMutexEnforcesSingleInstance(t *testing.T) {
	name := fmt.Sprintf("LaggingVPNTestMutex-%d-%d", os.Getpid(), time.Now().UnixNano())

	release1, already1, err1 := acquireNamedMutex(name)
	if err1 != nil {
		t.Fatalf("first acquireNamedMutex returned error: %v", err1)
	}
	if already1 {
		t.Fatalf("expected first acquireNamedMutex to succeed, got alreadyRunning=true")
	}
	if release1 == nil {
		t.Fatalf("expected non-nil release func")
	}

	release2, already2, err2 := acquireNamedMutex(name)
	if err2 != nil {
		release1()
		t.Fatalf("second acquireNamedMutex returned error: %v", err2)
	}
	if !already2 {
		if release2 != nil {
			release2()
		}
		release1()
		t.Fatalf("expected second acquireNamedMutex to report alreadyRunning=true")
	}

	release1()

	release3, already3, err3 := acquireNamedMutex(name)
	if err3 != nil {
		t.Fatalf("third acquireNamedMutex after release returned error: %v", err3)
	}
	if already3 {
		t.Fatalf("expected third acquireNamedMutex after release to succeed, got alreadyRunning=true")
	}
	if release3 != nil {
		release3()
	}
}
