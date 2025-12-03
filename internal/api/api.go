package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/dragsbruh/postmistress/internal/common"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

func Start(ctx context.Context, wg *sync.WaitGroup, bindAddress, authString string, testEnabled bool) error {
	defer wg.Done()

	server := http.Server{
		Addr:    bindAddress,
		Handler: router(authString, testEnabled),
	}

	go func() {
		log.Info().Str("address", bindAddress).Msg("api server listening on bind address")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("error serving api")
		}
	}()

	<-ctx.Done()

	sctx, scancel := context.WithTimeout(context.Background(), time.Second*5)
	defer scancel()

	if err := server.Shutdown(sctx); err != nil {
		log.Err(err).Msg("error shutting down api")
	} else {
		log.Info().Msg("api server closed successfully")
	}

	return nil
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

func router(authString string, testEnabled bool) http.Handler {
	r := http.NewServeMux()

	r.Handle("GET /initiate", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		if authString != "" && r.Header.Get("AUTHORIZATION") != authString {
			w.WriteHeader(401)
			log.Error().Msg("unauthorized initiate blocked")
			return
		}

		target := r.URL.Query().Get("target")

		tcp, err := net.Dial("tcp", target)
		if err != nil {
			w.WriteHeader(500)
			w.Write([]byte("could not dial remote"))
			log.Err(err).Msg("could not dial remote while initiating connection")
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

	if testEnabled {
		r.Handle("GET /test", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithCancel(r.Context())
			defer cancel()

			if authString != "" && r.Header.Get("AUTHORIZATION") != authString {
				w.WriteHeader(401)
				log.Error().Msg("unauthorized test blocked")
				return
			}

			ws, err := upgrader.Upgrade(w, r, http.Header{})
			if err != nil {
				w.Write([]byte("could not upgrade connection to websocket"))
				return
			}
			defer ws.Close()

			go func() {
				defer cancel()
				if err := common.WebsocketToWriter(ws, os.Stdout); err != nil {
					log.Err(err).Msg("error writing to stdout")
				}
			}()

			go func() {
				defer cancel()
				if err := common.ReaderToWebsocket(os.Stdin, ws); err != nil {
					log.Err(err).Msg("error writing to stdout")
				}
			}()

			<-ctx.Done()
		}))
	}

	return r
}
