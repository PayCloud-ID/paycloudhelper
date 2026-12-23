// These tests use a fake broker through the test hook. They prove that Push waits
// on its own confirmation, not the library's delivery-tag matching; the real
// PublishWithDeferredConfirmWithContext path is covered only against a real broker.

package paycloudhelper

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// fakeConfirmBroker models a confirm-mode channel: every publish gets the next
// delivery tag, and the broker later confirms (ack or nack) or never confirms
// it, according to decide. Confirmations arrive asynchronously, like the real
// broker's basic.ack / basic.nack frames.
type fakeConfirmBroker struct {
	tag    atomic.Uint64
	decide func(body []byte) (confirm, ack bool)
}

// attach wires the fake broker into the client's Push publish seam.
func (b *fakeConfirmBroker) attach(c *AmqpClient) {
	c.publishConfirmForTest = func(_ context.Context, _, _ string, _, _ bool, msg amqp.Publishing) (publishConfirmation, error) {
		b.tag.Add(1)
		fc := newFakeConfirmation()
		if confirm, ack := b.decide(msg.Body); confirm {
			go fc.resolve(ack)
		}
		return fc, nil
	}
	// UnsafePush / PushWithTTL publish on the same channel; the broker
	// confirms those too, but nobody waits for the answer.
	c.publishForTest = func(context.Context, string, string, bool, bool, amqp.Publishing) error {
		b.tag.Add(1)
		return nil
	}
}

// fakeConfirmation is a test publishConfirmation resolved by the fake broker.
type fakeConfirmation struct {
	done chan struct{}
	once sync.Once
	ack  atomic.Bool
}

func newFakeConfirmation() *fakeConfirmation {
	return &fakeConfirmation{done: make(chan struct{})}
}

func (f *fakeConfirmation) resolve(ack bool) {
	f.once.Do(func() {
		f.ack.Store(ack)
		close(f.done)
	})
}

func (f *fakeConfirmation) Done() <-chan struct{} { return f.done }

func (f *fakeConfirmation) Acked() bool {
	select {
	case <-f.done:
		return f.ack.Load()
	default:
		return false
	}
}

// confirmsFromNotify adapts the older tests' style (a channel of
// confirmations fed in publish order) to Push's per-publish seam: each publish
// takes the next confirmation from notify. publish may be nil.
func confirmsFromNotify(notify <-chan amqp.Confirmation, publish func(context.Context, string, string, bool, bool, amqp.Publishing) error) func(context.Context, string, string, bool, bool, amqp.Publishing) (publishConfirmation, error) {
	return func(ctx context.Context, ex, key string, mandatory, immediate bool, msg amqp.Publishing) (publishConfirmation, error) {
		if publish != nil {
			if err := publish(ctx, ex, key, mandatory, immediate, msg); err != nil {
				return nil, err
			}
		}
		fc := newFakeConfirmation()
		go func() {
			cf, ok := <-notify
			fc.resolve(ok && cf.Ack)
		}()
		return fc, nil
	}
}

func newConfirmTestClient(t *testing.T, b *fakeConfirmBroker) *AmqpClient {
	t.Helper()
	c := &AmqpClient{
		m:         &sync.Mutex{},
		isReady:   true,
		queueName: "q",
		done:      make(chan bool),
	}
	b.attach(c)
	return c
}

func setPushTiming(t *testing.T, timeout time.Duration, retries int) {
	t.Helper()
	prevT, prevR, prevResend := PushTimeout, PushMaxRetries, amqpResendDelayForTestNs.Load()
	PushTimeout = timeout
	PushMaxRetries = retries
	amqpResendDelayForTestNs.Store(uint64(time.Millisecond))
	t.Cleanup(func() {
		PushTimeout = prevT
		PushMaxRetries = prevR
		amqpResendDelayForTestNs.Store(prevResend)
	})
}

// TestAmqpClient_Push_IgnoresConfirmOfEarlierUnsafePush: an UnsafePush on the
// same channel is acked by the broker; a following Push whose own message the
// broker never confirms must not borrow that earlier ack.
func TestAmqpClient_Push_IgnoresConfirmOfEarlierUnsafePush(t *testing.T) {
	b := &fakeConfirmBroker{decide: func(body []byte) (bool, bool) {
		return string(body) == "unsafe", true // only the UnsafePush is ever confirmed
	}}
	c := newConfirmTestClient(t, b)
	setPushTiming(t, 200*time.Millisecond, 3)

	if err := c.UnsafePush([]byte("unsafe")); err != nil {
		t.Fatalf("UnsafePush: %v", err)
	}
	time.Sleep(20 * time.Millisecond) // let the broker ack the UnsafePush

	err := c.Push([]byte("lost"))
	if err == nil {
		t.Fatal("Push returned nil for a message the broker never confirmed (took another publish's ack)")
	}
	if !strings.Contains(err.Error(), "confirmation timeout") {
		t.Fatalf("Push err=%v want confirmation timeout", err)
	}
}

// TestAmqpClient_Push_ConcurrentConfirmsMatchedPerPublish: concurrent Push calls
// on one channel each see the broker's answer for their own message only.
// Messages prefixed "ok" are acked; messages prefixed "bad" are always nacked.
func TestAmqpClient_Push_ConcurrentConfirmsMatchedPerPublish(t *testing.T) {
	b := &fakeConfirmBroker{decide: func(body []byte) (bool, bool) {
		return true, strings.HasPrefix(string(body), "ok")
	}}
	c := newConfirmTestClient(t, b)
	setPushTiming(t, 2*time.Second, 3)

	const n = 32
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			body := fmt.Sprintf("ok-%d", i)
			if i%2 == 1 {
				body = fmt.Sprintf("bad-%d", i)
			}
			errs[i] = c.Push([]byte(body))
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if i%2 == 0 && err != nil {
			t.Errorf("Push ok-%d: got err=%v, want nil (its own message was acked)", i, err)
		}
		if i%2 == 1 && err == nil {
			t.Errorf("Push bad-%d: got nil, want error (its own message was always nacked)", i)
		}
	}
}

// TestAmqpClient_Push_NoConfirmModeDoesNotRepublish: without confirm mode the
// message cannot be confirmed, so Push reports it instead of publishing again.
func TestAmqpClient_Push_NoConfirmModeDoesNotRepublish(t *testing.T) {
	var publishes atomic.Int32
	c := &AmqpClient{
		m:       &sync.Mutex{},
		isReady: true,
		done:    make(chan bool),
		publishConfirmForTest: func(context.Context, string, string, bool, bool, amqp.Publishing) (publishConfirmation, error) {
			publishes.Add(1)
			return nil, errNoConfirmMode
		},
	}
	setPushTiming(t, time.Second, 3)

	err := c.Push([]byte(`{}`))
	if !errors.Is(err, errNoConfirmMode) {
		t.Fatalf("Push err=%v want errNoConfirmMode", err)
	}
	if n := publishes.Load(); n != 1 {
		t.Fatalf("publishes=%d want 1", n)
	}
}

// TestAmqpClient_Push_ChannelCloseWhileWaitingRetries: a deferred confirmation
// resolved as nack (amqp091-go does this when the channel closes) is retried.
func TestAmqpClient_Push_ChannelCloseWhileWaitingRetries(t *testing.T) {
	var publishes atomic.Int32
	c := &AmqpClient{
		m:       &sync.Mutex{},
		isReady: true,
		done:    make(chan bool),
		publishConfirmForTest: func(context.Context, string, string, bool, bool, amqp.Publishing) (publishConfirmation, error) {
			fc := newFakeConfirmation()
			fc.resolve(publishes.Add(1) > 1) // first attempt: channel closed (nack); second: ack
			return fc, nil
		},
	}
	setPushTiming(t, time.Second, 3)

	if err := c.Push([]byte(`{}`)); err != nil {
		t.Fatalf("Push err=%v want nil after retry", err)
	}
	if n := publishes.Load(); n != 2 {
		t.Fatalf("publishes=%d want 2", n)
	}
}
