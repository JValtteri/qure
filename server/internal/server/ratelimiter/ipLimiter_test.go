package ratelimiter

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"testing"
	"time"
)


func TestGetBucket(t *testing.T) {
	var ipLimiter = IPLimiter{
		bucketConfig:	bucketConfig{maxTokens: 60000, tokensPerMinute: 1},
		buckets:		make(map[IP]*LimitRule),
		lastResetTime:	time.Now(),
	}
	var bucket1 = ipLimiter.GetBucket("first")
	var bucket2 = ipLimiter.GetBucket("first")
	if bucket1.tokens != bucket2.tokens {
		t.Fatalf("Expected: '%v', Got: '%v'\n", bucket2.tokens, bucket1.tokens)
	}
	bucket2.tokens = 0
	var bucket3 = ipLimiter.GetBucket("second")
	if bucket2.tokens == 60000 {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "!60000", bucket2.tokens)
	}
	if bucket3.tokens != 60000 {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "60000", bucket3.tokens)
	}
}

func TestWatchdog(t *testing.T) {
	var ipLimiter = IPLimiter{
		bucketConfig:	bucketConfig{maxTokens: 60000, tokensPerMinute: 1},
		buckets:		make(map[IP]*LimitRule),
		lastResetTime:	time.Now(),
	}
	bucket := ipLimiter.GetBucket("first")
	bucket.tokens = 0
	// Use a 100ms interval so the immediate checks below cannot race the tick.
	go ipLimiterWatchdog(&ipLimiter, 100.0/60000.0, 90)

	if got := ipLimiter.GetBucket("first"); got != bucket || got.tokens == 60000 {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "!60000", got.tokens)
	}
	waitForNewBucket(t, &ipLimiter, bucket)
	if got := ipLimiter.GetBucket("first"); got.tokens != 60000 {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "60000", got.tokens)
	}

	bucket = ipLimiter.GetBucket("first")
	bucket.tokens = 0
	if got := ipLimiter.GetBucket("first"); got != bucket || got.tokens == 60000 {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "!60000", got.tokens)
	}
	waitForNewBucket(t, &ipLimiter, bucket)
	if got := ipLimiter.GetBucket("first"); got.tokens != 60000 {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "60000", got.tokens)
	}
}

func waitForNewBucket(t *testing.T, ipLimiter *IPLimiter, previous *LimitRule) {
	t.Helper()
	timeout := time.After(2 * time.Second)
	for {
		select {
		case <-timeout:
			t.Fatal("watchdog did not clear buckets")
		default:
		}
		if ipLimiter.GetBucket("first") != previous {
			return
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWatchdogLimiterReport(t *testing.T) {
	var ipLimiter = IPLimiter{
		bucketConfig:	bucketConfig{maxTokens: 60000, tokensPerMinute: 1},
		buckets:		make(map[IP]*LimitRule),
		lastResetTime:	time.Now(),
	}
	var bucket = ipLimiter.GetBucket("first")
	bucket.tokens = 0
	go ipLimiterWatchdog(&ipLimiter, (1/(60000.0-10)), 90)
	for range 110 {
		bucket.Allow()
	}
	time.Sleep(time.Millisecond * 10)
	bucket = ipLimiter.GetBucket("first")
	if bucket.tokens != 60000 {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "!60000", bucket.tokens)
	}
	t.Log("^^^^^^ Above should be Rate Limit Summary ^^^^^^")
}

func TestCreateNewIPLimiterRule(t *testing.T) {
	ipLimiter := NewIPLimiterRule(RateLimiterConfig{
		MaxTokens:			6000,
		TokensPerMinute:	1,
		ResetMinutes:		(1/(60000.0-10)),
		AlertLimit:			90,
	})
	var bucket = ipLimiter.GetBucket("first")
	bucket.tokens = 0
	for range 110 {
		bucket.Allow()
	}
	time.Sleep(time.Millisecond * 30)
	bucket = ipLimiter.GetBucket("first")
	if !bucket.Allow() {
		t.Fatalf("Expected: '%v', Got: '%v'\n", "ok", "not")
	}
}

type capturedLogs struct {
	mutex   sync.Mutex
	lines   []string
	newLine chan string
}

func (c *capturedLogs) Write(p []byte) (int, error) {
	line := string(p)
	c.mutex.Lock()
	c.lines = append(c.lines, line)
	c.mutex.Unlock()
	select {
	case c.newLine <- line:
	default:
	}
	return len(p), nil
}

func TestWatchdogReportsConcurrentBlockedHits(t *testing.T) {
	const (
		ip              = "203.0.113.7"
		blockedRequests = 200
	)
	var rule = NewLimiter(0, 0)
	var ipLimiter = IPLimiter{
		bucketConfig:	bucketConfig{maxTokens: 0, tokensPerMinute: 0},
		buckets:		map[IP]*LimitRule{IP(ip): rule},
		lastResetTime:	time.Now(),
	}
	var logs = &capturedLogs{newLine: make(chan string, 8)}
	var previousOutput = log.Writer()
	log.SetOutput(logs)
	t.Cleanup(func() { log.SetOutput(previousOutput) })

	// The watchdog starts before the requests so its read runs without a
	// happens-before edge from any Allow call.
	go ipLimiterWatchdog(&ipLimiter, 1.0/600.0, 0) // 100ms reset interval

	var wg sync.WaitGroup
	for range blockedRequests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rule.Allow() {
				t.Errorf("Expected: '%v', Got: '%v'\n", false, true)
			}
		}()
	}
	wg.Wait()

	var report string
	timeout := time.After(3 * time.Second)
reportLoop:
	for {
		select {
		case line := <-logs.newLine:
			if strings.Contains(line, ip) {
				report = line
				break reportLoop
			}
		case <-timeout:
			logs.mutex.Lock()
			defer logs.mutex.Unlock()
			t.Fatalf("Watchdog did not report %s; logs: %q\n", ip, logs.lines)
		}
	}

	var want = fmt.Sprintf("RATE LIMITER: %s: %d limiter hits", ip, blockedRequests)
	if !strings.Contains(report, want) {
		t.Fatalf("Expected: '%v', Got: '%v'\n", want, report)
	}
}
