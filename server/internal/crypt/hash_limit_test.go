package crypt

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestArgon2ConcurrencyIsCapped holds every slot open inside the operation
// observer, then checks that further operations fail promptly with ErrBusy and
// that no more than the cap ever run at once.
func TestArgon2ConcurrencyIsCapped(t *testing.T) {
	const limit = 2
	const extra = 3
	const wait = 50 * time.Millisecond
	t.Cleanup(SetHashConcurrencyForTest(limit, wait))

	release := make(chan struct{})
	entered := make(chan struct{}, limit+extra)
	var running, maxRunning atomic.Int64
	t.Cleanup(ObserveHashOperationsForTest(func() {
		now := running.Add(1)
		for {
			seen := maxRunning.Load()
			if now <= seen || maxRunning.CompareAndSwap(seen, now) {
				break
			}
		}
		entered <- struct{}{}
		<-release
		running.Add(-1)
	}))

	hash := createHash("password")
	var holders sync.WaitGroup
	for range limit {
		holders.Add(1)
		go func() {
			defer holders.Done()
			if _, err := CompareToHash("password", hash); err != nil {
				t.Errorf("slot holder failed: %v", err)
			}
		}()
	}
	for range limit {
		<-entered
	}

	var busy atomic.Int64
	var excess sync.WaitGroup
	start := time.Now()
	for i := range extra {
		excess.Add(1)
		go func() {
			defer excess.Done()
			var err error
			if i%2 == 0 {
				_, err = GenerateHash("password")
			} else {
				_, err = CompareToHash("password", hash)
			}
			if errors.Is(err, ErrBusy) {
				busy.Add(1)
			}
		}()
	}
	excess.Wait()
	elapsed := time.Since(start)
	close(release)
	holders.Wait()

	if got := busy.Load(); got != extra {
		t.Errorf("%d of %d excess operations failed busy, want all", got, extra)
	}
	if elapsed > wait+time.Second {
		t.Errorf("excess operations took %v to fail, want about %v", elapsed, wait)
	}
	if got := maxRunning.Load(); got > limit {
		t.Errorf("%d Argon2id operations ran at once, cap is %d", got, limit)
	}
}

func TestArgon2OperationWaitsForAFreeSlot(t *testing.T) {
	t.Cleanup(SetHashConcurrencyForTest(1, 5*time.Second))
	release := make(chan struct{})
	entered := make(chan struct{}, 2)
	var first atomic.Bool
	first.Store(true)
	t.Cleanup(ObserveHashOperationsForTest(func() {
		if first.CompareAndSwap(true, false) {
			entered <- struct{}{}
			<-release
		}
	}))

	hash := createHash("password")
	done := make(chan error, 1)
	go func() {
		_, err := CompareToHash("password", hash)
		done <- err
	}()
	<-entered

	waiter := make(chan error, 1)
	go func() {
		match, err := CompareToHash("password", hash)
		if err == nil && !match {
			err = errors.New("no match")
		}
		waiter <- err
	}()
	time.Sleep(20 * time.Millisecond)
	close(release)

	if err := <-done; err != nil {
		t.Errorf("first operation: %v", err)
	}
	if err := <-waiter; err != nil {
		t.Errorf("waiting operation should get the freed slot, got %v", err)
	}
}
