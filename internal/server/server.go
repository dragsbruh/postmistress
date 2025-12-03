package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"

	"github.com/dragsbruh/postmistress/internal/common"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

func Start(ctx context.Context, wg *sync.WaitGroup, bindAddress, websocketAddress, authString string) error {
	defer wg.Done()

	listener, err := net.Listen("tcp", bindAddress)
	if err != nil {
		log.Err(err).Msg("error listening on bind address")
		return fmt.Errorf("listen on bind address: %w", err)
	}
	log.Info().Str("address", bindAddress).Msg("mail listener listening on bind address")

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
				}

				log.Err(err).Msg("error accepting connection")
				continue
			}

			go handleClient(ctx, conn, websocketAddress, authString)
		}
	}()

	<-ctx.Done()

	if err := listener.Close(); err != nil {
		log.Err(err).Msg("error closing mail listener")
	} else {
		log.Info().Msg("mail server closed successfully")
	}

	return nil
}

func handleClient(parent context.Context, tcp net.Conn, websocketAddress, authString string) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	defer tcp.Close()

	ws, _, err := websocket.DefaultDialer.Dial(websocketAddress, http.Header(map[string][]string{
		"Authorization": {authString},
	}))
	if err != nil {
		log.Err(err).Msg("error connecting to downstream websocket to forward incoming connection")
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
			log.Err(err).Msg("error writing to reader")
		}
	}()

	<-ctx.Done()
}
