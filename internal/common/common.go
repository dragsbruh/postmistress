package common

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/gorilla/websocket"
)

func WebsocketToWriter(ws *websocket.Conn, writer io.Writer) error {
	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			if !isNormalCloseIsh(err) {
				return fmt.Errorf("error reading from websocket: %w", err)
			}
			return nil
		}

		written := 0
		for written < len(msg) {
			n, err := writer.Write(msg[written:])
			if err != nil {
				if !isNormalCloseIsh(err) {
					return fmt.Errorf("error writing to writer: %w", err)
				}
				return nil
			}
			written += n
		}
	}
}

func ReaderToWebsocket(reader io.Reader, ws *websocket.Conn) error {
	buf := make([]byte, 4096)
	for {
		n, err := reader.Read(buf)
		if err != nil {
			if !isNormalCloseIsh(err) {
				return fmt.Errorf("error reading from reader: %w", err)
			}
			return nil
		}

		if err := ws.WriteMessage(websocket.BinaryMessage, buf[:n]); err != nil {
			if !isNormalCloseIsh(err) {
				return fmt.Errorf("error writing to websocket: %w", err)
			}
			return nil
		}
	}
}

func isNormalCloseIsh(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, io.EOF) ||
		errors.Is(err, net.ErrClosed) {
		return true
	}

	if strings.Contains(err.Error(), "closed") {
		return true
	}

	if websocket.IsCloseError(err,
		websocket.CloseAbnormalClosure,
		websocket.CloseNormalClosure,
		websocket.CloseGoingAway,
		websocket.CloseNoStatusReceived,
	) {
		return true
	}

	return false
}
