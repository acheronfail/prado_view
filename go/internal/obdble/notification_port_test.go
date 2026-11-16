package obdble

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func TestNotificationsPreserveELMStreamAcrossPacketBoundaries(t *testing.T) {
	p := newNotificationPort(time.Second)
	defer p.Close()
	first := []byte("41 06")
	p.receive(first)
	first[0] = 'X' // Native callback buffers may be reused after returning.
	p.receive([]byte(" 80\r"))
	p.receive([]byte(">"))
	var got []byte
	for len(got) < len("41 06 80\r>") {
		var b [3]byte
		n, err := p.Read(b[:])
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, b[:n]...)
	}
	if string(got) != "41 06 80\r>" {
		t.Fatalf("corrupt ELM response: %q", got)
	}
}

func TestDisconnectAndCloseWakeBlockedReads(t *testing.T) {
	for _, failure := range []error{os.ErrClosed, io.EOF} {
		t.Run(failure.Error(), func(t *testing.T) {
			p := newNotificationPort(time.Hour)
			done := make(chan error, 1)
			go func() { _, err := p.Read(make([]byte, 10)); done <- err }()
			p.fail(failure)
			p.receive([]byte("late notification"))
			p.Close() // Repeated close must not replace the actual link error.
			select {
			case err := <-done:
				if !errors.Is(err, failure) {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("read stuck after disconnect")
			}
			if _, err := p.Write([]byte("ATZ\r")); !errors.Is(err, failure) {
				t.Fatal(err)
			}
		})
	}
}

func TestNativeWriteFailureRetiresStream(t *testing.T) {
	p := newNotificationPort(time.Second)
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.serve(func(data []byte) (int, error) {
			if !bytes.Equal(data, []byte("01061\r")) {
				t.Errorf("unexpected command %q", data)
			}
			return 2, io.ErrUnexpectedEOF
		})
	}()
	if _, err := p.Write([]byte("01061\r")); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
	<-done
	if _, err := p.Write([]byte("01081\r")); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("failed connection reused: %v", err)
	}
}

func TestTimedOutWriteCannotFeedAnotherCommand(t *testing.T) {
	p := newNotificationPort(20 * time.Millisecond)
	entered := make(chan struct{})
	release := make(chan struct{})
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		p.serve(func(data []byte) (int, error) { close(entered); <-release; return len(data), nil })
	}()
	writeDone := make(chan error, 1)
	go func() { _, err := p.Write([]byte("01061\r")); writeDone <- err }()
	<-entered
	if err := <-writeDone; !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(err)
	}
	p.receive([]byte("41 06 80\r>"))
	if _, err := p.Write([]byte("01081\r")); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("timed-out connection reused: %v", err)
	}
	close(release)
	select {
	case <-workerDone:
	case <-time.After(time.Second):
		t.Fatal("late write did not clean up")
	}
}

func TestOverflowFailsInsteadOfDroppingResponseBytes(t *testing.T) {
	p := newNotificationPort(time.Second)
	p.receive(make([]byte, 64*1024))
	p.receive([]byte{1})
	if _, err := p.Read(make([]byte, 1)); err == nil {
		t.Fatal("overflow silently corrupted stream")
	}
}

func TestReadTimeoutAndSuccessfulWrite(t *testing.T) {
	p := newNotificationPort(20 * time.Millisecond)
	defer p.Close()
	if _, err := p.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.serve(func(data []byte) (int, error) { p.receive([]byte("OK\r>")); return len(data), nil })
	}()
	if n, err := p.Write([]byte("ATE0\r")); err != nil || n != 5 {
		t.Fatal(n, err)
	}
	response := make([]byte, 4)
	if _, err := io.ReadFull(p, response); err != nil || string(response) != "OK\r>" {
		t.Fatal(string(response), err)
	}
	p.Close()
	<-done
}
