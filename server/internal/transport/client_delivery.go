package transport

import (
	"context"
	"errors"

	"github.com/coder/websocket"
)

var (
	ErrClientDeliveryNotInitialized = errors.New("client delivery not initialized")
	ErrClientWriterNotStarted       = errors.New("client writer not started")
)

type clientDeliveryState uint8

const (
	clientDeliveryOpen clientDeliveryState = iota
	clientDeliverySealing
	clientDeliveryAborted
)

// RequestGracefulClose records the first graceful close request and seals the
// outbox. Sealing rejects new frames while preserving frames already accepted
// for the writer to drain.
func (c *Client) RequestGracefulClose(
	code websocket.StatusCode,
	reason string,
) {
	c.deliveryMu.Lock()
	if c.deliveryState != clientDeliveryOpen {
		c.deliveryMu.Unlock()
		return
	}

	c.deliveryState = clientDeliverySealing
	c.closeRequest = writerCloseRequest{
		code:   code,
		reason: reason,
	}
	outbox := c.outbox
	c.deliveryMu.Unlock()

	outbox.Seal()
}

// AbortDelivery records the first terminal close request, escalates an open or
// gracefully sealing client to aborted, and discards queued frames. Once
// aborted, later close requests cannot replace the first abort decision.
func (c *Client) AbortDelivery(
	cause error,
	code websocket.StatusCode,
	reason string,
) bool {
	c.deliveryMu.Lock()
	if c.deliveryState == clientDeliveryAborted {
		c.deliveryMu.Unlock()
		return false
	}

	c.deliveryState = clientDeliveryAborted
	c.closeRequest = writerCloseRequest{
		code:   code,
		reason: reason,
	}
	outbox := c.outbox
	cancelWriter := c.writerCancel
	activeSelection := c.activeSelection
	activeWriteStop := c.activeWriteStop
	c.activeSelection = nil
	c.activeWriteStop = nil
	c.deliveryMu.Unlock()

	outbox.Abort(cause)
	if activeWriteStop != nil {
		activeWriteStop()
		if c.deliveryMetrics != nil {
			c.deliveryMetrics.activeWriteCancellations.Add(1)
		}
	}
	if cancelWriter != nil {
		cancelWriter()
	}
	activeSelection.complete()
	return true
}

// closeRequestSnapshot returns the writer's current fixed graceful-close
// request. Before a lifecycle request, normal closure is the safe default.
func (c *Client) closeRequestSnapshot() writerCloseRequest {
	c.deliveryMu.Lock()
	defer c.deliveryMu.Unlock()

	if c.deliveryState == clientDeliveryOpen {
		return writerCloseRequest{
			code: websocket.StatusNormalClosure,
		}
	}

	return c.closeRequest
}

// runWriter connects the pure writer to Client-owned completion state. The
// caller is responsible for starting this method exactly once in a goroutine.
func (c *Client) runWriter(
	ctx context.Context,
	socket clientSocketWriter,
	config WriterConfig,
) {
	c.deliveryMu.Lock()
	outbox := c.outbox
	metrics := c.deliveryMetrics
	c.deliveryMu.Unlock()

	if metrics != nil {
		metrics.writerStarted()
		defer metrics.writerFinished()
		socket = metrics.measureSocket(socket)
	}

	err := runClientWriter(
		ctx,
		socket,
		outbox,
		config,
		c.closeRequestSnapshot,
		c,
	)
	c.completeWriter(err)
}

func (c *Client) claimWriterSelection(
	selection *outboundSelection,
) bool {
	c.deliveryMu.Lock()
	defer c.deliveryMu.Unlock()
	if c.deliveryState == clientDeliveryAborted {
		return false
	}
	c.activeSelection = selection
	return true
}

func (c *Client) setActiveWriteStop(
	selection *outboundSelection,
	cancel context.CancelFunc,
) bool {
	c.deliveryMu.Lock()
	defer c.deliveryMu.Unlock()
	if c.deliveryState == clientDeliveryAborted ||
		c.activeSelection != selection {
		return false
	}
	c.activeWriteStop = cancel
	return true
}

func (c *Client) completeWriterSelection(
	selection *outboundSelection,
) {
	c.deliveryMu.Lock()
	if c.activeSelection == selection {
		c.activeSelection = nil
		c.activeWriteStop = nil
	}
	c.deliveryMu.Unlock()
	selection.complete()
}

// completeWriter publishes the first writer result and closes writerDone
// exactly once. The result is stored before channel closure so WaitWriter
// observes it after receiving completion.
func (c *Client) completeWriter(err error) {
	c.writerDoneOnce.Do(func() {
		c.deliveryMu.Lock()
		c.writerErr = err
		done := c.writerDone
		cancelSession := c.sessionCancel
		c.deliveryMu.Unlock()

		close(done)
		if cancelSession != nil {
			cancelSession()
		}
	})
}

// WaitWriter waits until the client's sole writer completes or the caller's
// context ends.
func (c *Client) WaitWriter(ctx context.Context) error {
	c.deliveryMu.Lock()
	done := c.writerDone
	c.deliveryMu.Unlock()

	if done == nil {
		return ErrClientWriterNotStarted
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		c.deliveryMu.Lock()
		err := c.writerErr
		c.deliveryMu.Unlock()
		return err
	}
}

// ShutdownClients requests one graceful server-going-away close for every
// currently registered client and returns how many writers did not report
// completion before ctx ended.
func (s *Server) ShutdownClients(ctx context.Context) int {
	clients := s.registeredClientsSnapshot()
	for _, client := range clients {
		client.RequestGracefulClose(
			websocket.StatusGoingAway,
			serverShutdownCloseReason,
		)
	}

	completions := make(chan bool, len(clients))
	for _, client := range clients {
		client.deliveryMu.Lock()
		done := client.writerDone
		client.deliveryMu.Unlock()

		go func(done <-chan struct{}) {
			if done == nil {
				completions <- false
				return
			}

			// Prefer an already-published writer result even when the shutdown
			// context expired at the same time.
			select {
			case <-done:
				completions <- true
				return
			default:
			}

			select {
			case <-done:
				completions <- true
			case <-ctx.Done():
				completions <- false
			}
		}(done)
	}

	unfinished := 0
	for range clients {
		if completed := <-completions; !completed {
			unfinished++
		}
	}
	return unfinished
}
