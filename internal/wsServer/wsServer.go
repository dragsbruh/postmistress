package wsServer

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/dragsbruh/postmistress/internal/common"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

func Start(ctx context.Context, bindAddress, authString string) error {
	server := http.Server{
		Addr:    bindAddress,
		Handler: router(authString),
	}

	go func() {
		log.Info().Str("address", bindAddress).Msg("websocket server listening on bind address")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("error listening in websocket server")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("context cancelled, shutting down websocket server")

	sctx, scancel := context.WithTimeout(context.Background(), time.Second*5)
	defer scancel()

	if err := server.Shutdown(sctx); err != nil {
		log.Err(err).Msg("error shutting down websocket server")
	} else {
		log.Info().Msg("websocket server closed successfully")
	}

	return nil
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

func router(authString string) http.Handler {
	r := http.NewServeMux()

	r.Handle("GET /connect", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		if authString != "" && r.Header.Get("Authorization") != authString {
			log.Error().Str("remote", r.RemoteAddr).Msg("unauthorized websocket connection blocked")
			w.WriteHeader(401)
			return
		}

		target := r.URL.Query().Get("target")

		tcp, err := net.Dial("tcp", target)
		if err != nil {
			log.Err(err).Str("target", target).Msg("could not dial target to initiate tcp connection")
			w.WriteHeader(500)
			w.Write([]byte("could not dial target"))
			return
		}
		defer tcp.Close()

		ws, err := upgrader.Upgrade(w, r, http.Header{})
		if err != nil {
			w.Write([]byte("could not upgrade connection to websocket"))
			return
		}
		defer ws.Close()

		go func() {
			defer cancel()
			if err := common.ReaderToWebsocket(tcp, ws); err != nil {
				log.Err(err).Msg("error forwarding tcp to ws")
			}
		}()

		go func() {
			defer cancel()
			if err := common.WebsocketToWriter(ws, tcp); err != nil {
				log.Err(err).Msg("error forwarding ws to tcp")
			}
		}()

		<-ctx.Done()
	}))

	return r
}
