package tcpServer

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/dragsbruh/postmistress/internal/common"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

func Start(ctx context.Context, bindAddress, websocketAddress, authString string) error {
	listener, err := net.Listen("tcp", bindAddress)
	if err != nil {
		return fmt.Errorf("listen on tcp address: %w", err)
	}
	log.Info().Str("address", bindAddress).Msg("tcp listener listening on tcp address")

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
				}

				log.Err(err).Msg("error accepting tcp connection")
				continue
			}

			go handleClient(ctx, conn, websocketAddress, authString)
		}
	}()

	<-ctx.Done()
	log.Info().Msg("context cancelled, shutting down tcp server")

	if err := listener.Close(); err != nil {
		log.Err(err).Msg("error closing tcp server")
	} else {
		log.Info().Msg("tcp server closed successfully")
	}

	return nil
}

func handleClient(parentCtx context.Context, tcp net.Conn, websocketAddress, authString string) {
	defer tcp.Close()

	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	ws, _, err := websocket.DefaultDialer.Dial(websocketAddress, http.Header(map[string][]string{
		"Authorization": {authString},
	}))
	if err != nil {
		log.Err(err).Msg("error connecting to downstream websocket to forward tcp incoming connection")
		return
	}
	defer ws.Close()

	go func() {
		defer cancel()
		if err := common.ReaderToWebsocket(tcp, ws); err != nil {
			log.Err(err).Msg("error writing to websocket")
		}
	}()

	go func() {
		defer cancel()
		if err := common.WebsocketToWriter(ws, tcp); err != nil {
			log.Err(err).Msg("error writing to tcp")
		}
	}()

	<-ctx.Done()
}
