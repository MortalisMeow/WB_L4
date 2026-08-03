package or

import (
	"testing"
	"time"
)

func TestOr_NoChannels(t *testing.T) {
	orDone := Or()

	select {
	case _, ok := <-orDone:
		if ok {
			t.Error("Expected closed channel for no input channels")
		}
	case <-time.After(time.Second):
		t.Error("Channel should be immediately closed")
	}
}

func TestOr_SingleChannel(t *testing.T) {
	ch := make(chan interface{})

	orDone := Or(ch)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch)
	}()

	select {
	case <-orDone:
	case <-time.After(time.Second):
		t.Error("Channel should be closed within 1 second")
	}
}

func TestOr_MultipleChannels_FirstCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})

	orDone := Or(ch1, ch2, ch3)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch1)
	}()

	select {
	case <-orDone:
	case <-time.After(time.Second):
		t.Error("Channel should be closed when first channel closes")
	}

	select {
	case <-ch2:
		t.Error("ch2 should still be open")
	default:
	}

	select {
	case <-ch3:
		t.Error("ch3 should still be open")
	default:
	}
}

func TestOr_MultipleChannels_SecondCloses(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})

	orDone := Or(ch1, ch2, ch3)

	go func() {
		time.Sleep(100 * time.Millisecond)
		close(ch2)
	}()

	select {
	case <-orDone:
	case <-time.After(time.Second):
		t.Error("Channel should be closed when second channel closes")
	}
}

func TestOr_MultipleGoroutines_OnlyCloseOnce(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})

	orDone := Or(ch1, ch2)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch1)
	}()

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ch2)
	}()

	<-orDone

	select {
	case _, ok := <-orDone:
		if ok {
			t.Error("Channel should be closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Channel should remain closed")
	}

	time.Sleep(100 * time.Millisecond)
}

func TestOr_ContextCancellation(t *testing.T) {
	ctx := make(chan interface{})
	done1 := make(chan interface{})
	done2 := make(chan interface{})

	orDone := Or(ctx, done1, done2)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(ctx)
	}()

	select {
	case <-orDone:
	case <-time.After(time.Second):
		t.Error("Should be cancelled by context")
	}
}

func TestOr_LargeNumberOfChannels(t *testing.T) {
	n := 100

	channels := make([]chan interface{}, n)
	doneChannels := make([]<-chan interface{}, n)

	for i := 0; i < n; i++ {
		channels[i] = make(chan interface{})
		doneChannels[i] = channels[i]
	}

	orDone := Or(doneChannels...)

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(channels[99])
	}()

	select {
	case <-orDone:
	case <-time.After(time.Second):
		t.Error("Should be closed when any channel closes")
	}
}

func TestOr_AlreadyClosedChannel(t *testing.T) {
	closed := make(chan interface{})
	close(closed)

	open := make(chan interface{})

	orDone := Or(closed, open)

	select {
	case <-orDone:
	case <-time.After(100 * time.Millisecond):
		t.Error("Should be immediately closed when one channel is already closed")
	}
}
