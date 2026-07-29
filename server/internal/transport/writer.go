package transport

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/coder/websocket"
)

var (
	ErrClientWriteFailed  = errors.New("client data write failed")
	ErrClientWriteTimeout = errors.New("client data write timed out")
)

const (
	clientTooSlowCloseReason    = "client too slow"
	deliveryFailedCloseReason   = "delivery failed"
	duplicateSessionCloseReason = "character already online"
	serverShutdownCloseReason   = "server shutting down"
)

// clientSocketWriter is the smallest part of websocket.Conn needed by the
// writer. *websocket.Conn implements this interface directly.
//
// Tests can provide a fake implementation without opening a real socket.
type clientSocketWriter interface {
	Write(context.Context, websocket.MessageType, []byte) error
	Close(websocket.StatusCode, string) error
	CloseNow() error
}

// deliveryMetricsSocket keeps write accounting in the sole writer's socket
// path while delegating close ownership unchanged.
type deliveryMetricsSocket struct {
	clientSocketWriter
	metrics *deliveryMetrics
}

func (s *deliveryMetricsSocket) Write(
	ctx context.Context,
	messageType websocket.MessageType,
	payload []byte,
) error {
	s.metrics.writeAttempts.Add(1)

	err := s.clientSocketWriter.Write(ctx, messageType, payload)
	if err == nil {
		s.metrics.successfulWrites.Add(1)
		return nil
	}

	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(ctx.Err(), context.DeadlineExceeded) {
		s.metrics.writeTimeouts.Add(1)
	} else {
		s.metrics.otherWriteFailures.Add(1)
	}
	return err
}

// writerCloseRequest describes the graceful close the connection currently
// wants. Client stores this value behind its delivery mutex.
type writerCloseRequest struct {
	code   websocket.StatusCode
	reason string
}

// runClientWriter is the sole consumer of one outbox and the sole owner of
// socket output for that connection.
//
// closeRequest must return a concurrency-safe snapshot. Client provides the
// production mutex-protected implementation; focused writer tests can return a
// fixed value.
func runClientWriter(
	ctx context.Context,
	socket clientSocketWriter,
	outbox *outbox,
	config WriterConfig,
	closeRequest func() writerCloseRequest,
	owners ...*Client,
) error {
	var owner *Client
	if len(owners) > 0 {
		owner = owners[0]
	}
	for {
		selection, err := outbox.DequeueSelection(ctx)
		if err != nil {
			return finishClientWriter(socket, closeRequest, err)
		}
		if owner != nil && !owner.claimWriterSelection(selection) {
			selection.complete()
			return finishClientWriter(
				socket,
				closeRequest,
				ErrOutboxAborted,
			)
		}

		payload := selection.payload
		if len(selection.fragments) > 0 {
			payload, err = assembleMonsterState(
				selection.fragments,
				outbox.semantic.StateBatchMaxEntries,
				outbox.limits.MaxFrameBytes,
			)
			if err != nil {
				completeWriterSelection(owner, selection)
				failure := errors.Join(
					ErrClientWriteFailed,
					err,
				)
				outbox.Abort(failure)
				closeErr := socket.CloseNow()
				if closeErr != nil {
					return errors.Join(
						failure,
						fmt.Errorf(
							"close client socket immediately: %w",
							closeErr,
						),
					)
				}
				return failure
			}
			if owner != nil && owner.deliveryMetrics != nil {
				owner.deliveryMetrics.monsterAggregateFrames.Add(1)
				owner.deliveryMetrics.monsterAggregateEntries.Add(
					uint64(len(selection.fragments)),
				)
				separateBytes := selectionLogicalBytes(selection)
				if separateBytes > len(payload) {
					owner.deliveryMetrics.monsterEnvelopeBytesSaved.Add(
						uint64(separateBytes - len(payload)),
					)
				}
			}
		}

		// A new deadline context is created for every individual frame.
		writeCtx, cancel := context.WithTimeout(
			ctx,
			config.WriteTimeout,
		)
		if owner != nil &&
			!owner.setActiveWriteStop(selection, cancel) {
			cancel()
			completeWriterSelection(owner, selection)
			return finishClientWriter(
				socket,
				closeRequest,
				ErrOutboxAborted,
			)
		}

		writeErr := socket.Write(
			writeCtx,
			websocket.MessageText,
			payload,
		)

		// Capture the context result before cancel changes it to
		// context.Canceled.
		writeContextErr := writeCtx.Err()
		cancel()
		completeWriterSelection(owner, selection)

		if writeErr == nil {
			continue
		}

		failure := classifyClientWriteFailure(
			writeErr,
			writeContextErr,
		)

		// No later frame may be accepted after a socket write has failed.
		// This also clears any frames that remained behind the failed one.
		outbox.Abort(failure)

		// Once a data write has failed, another graceful socket write is not
		// trustworthy. Do not retry the frame and do not call Close.
		closeErr := socket.CloseNow()
		if closeErr != nil {
			return errors.Join(
				failure,
				fmt.Errorf("close client socket immediately: %w", closeErr),
			)
		}

		return failure
	}
}

func selectionLogicalBytes(selection *outboundSelection) int {
	if selection == nil {
		return 0
	}
	total := 0
	for _, reservation := range selection.reservations {
		if reservation == nil {
			continue
		}
		reservation.mu.Lock()
		total += reservation.logicalBytes
		reservation.mu.Unlock()
	}
	return total
}

func completeWriterSelection(
	owner *Client,
	selection *outboundSelection,
) {
	if owner != nil {
		owner.completeWriterSelection(selection)
		return
	}
	selection.complete()
}

func classifyClientWriteFailure(
	writeErr error,
	writeContextErr error,
) error {
	if errors.Is(writeErr, context.DeadlineExceeded) ||
		errors.Is(writeContextErr, context.DeadlineExceeded) {
		return errors.Join(
			ErrClientWriteFailed,
			ErrClientWriteTimeout,
			writeErr,
		)
	}

	return errors.Join(
		ErrClientWriteFailed,
		writeErr,
	)
}

// finishClientWriter handles termination that happened before entering or
// while waiting in Dequeue. At this point no socket data write has failed, so
// attempting one graceful close is still safe.
func finishClientWriter(
	socket clientSocketWriter,
	closeRequest func() writerCloseRequest,
	dequeueErr error,
) error {
	request := closeRequest()

	switch {
	case errors.Is(dequeueErr, ErrOutboxEntryLimit),
		errors.Is(dequeueErr, ErrOutboxByteLimit),
		errors.Is(dequeueErr, ErrOutboxTooOld):
		request = writerCloseRequest{
			code:   websocket.StatusPolicyViolation,
			reason: clientTooSlowCloseReason,
		}

	case errors.Is(dequeueErr, ErrFrameTooLarge):
		// This is a server-side delivery/configuration failure, not evidence
		// that the browser was consuming too slowly.
		request = writerCloseRequest{
			code:   websocket.StatusInternalError,
			reason: deliveryFailedCloseReason,
		}
	}

	closeErr := socket.Close(request.code, request.reason)

	// io.EOF is the successful sealed-and-drained outcome. It should not be
	// reported as a writer failure.
	if errors.Is(dequeueErr, io.EOF) {
		dequeueErr = nil
	}

	if closeErr != nil {
		closeErr = fmt.Errorf("gracefully close client socket: %w", closeErr)
	}

	return errors.Join(dequeueErr, closeErr)
}
