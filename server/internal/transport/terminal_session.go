package transport

import (
	"errors"

	"github.com/coder/websocket"
)

var errStopReadingAfterDrain = errors.New("stop reading after writer drain")

const (
	entryRejectedCloseReason = "entry rejected"
	entryUnavailableReason   = "entry unavailable"
	persistencePendingReason = "character still saving"
)

func (s *Server) rejectEnterWorld(
	client *Client,
	message any,
	code websocket.StatusCode,
	closeReason string,
) error {
	return s.enqueueTerminalResponse(client, message, code, closeReason)
}

func (s *Server) beginClientEnterWorld(client *Client) bool {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client == nil {
		return false
	}
	if _, registered := s.clients[client]; !registered ||
		client.enterWorldAttempted {
		return false
	}
	client.enterWorldAttempted = true
	return true
}

func (s *Server) enqueueTerminalResponse(
	client *Client,
	message any,
	code websocket.StatusCode,
	closeReason string,
) error {
	s.invalidateClientRoute(client)
	if err := s.EnqueueJSON(client, message); err != nil {
		return err
	}
	client.RequestGracefulClose(code, closeReason)
	s.stopClientReader(client)
	return errStopReadingAfterDrain
}

func (s *Server) stopClientAfterDrain(
	client *Client,
	code websocket.StatusCode,
	closeReason string,
) error {
	s.invalidateClientRoute(client)
	client.RequestGracefulClose(code, closeReason)
	s.stopClientReader(client)
	return errStopReadingAfterDrain
}

func (s *Server) clientReaderStopRequested(client *Client) bool {
	if client == nil {
		return false
	}
	client.deliveryMu.Lock()
	defer client.deliveryMu.Unlock()
	return client.readerStopRequested
}
