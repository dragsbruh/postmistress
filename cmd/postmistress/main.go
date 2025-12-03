package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dragsbruh/postmistress/internal/tcpServer"
	"github.com/dragsbruh/postmistress/internal/wsServer"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

var cmd = cli.Command{
	Name:                  "postmistress",
	Usage:                 "tcp->websocket proxy",
	EnableShellCompletion: true,
	Commands: []*cli.Command{
		{
			Name: "serve",
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:    "tcp-address",
					Usage:   "address to bind to for incoming tcp requests",
					Sources: cli.NewValueSourceChain(cli.EnvVar("TCP_ADDRESS")),
				},
				&cli.StringFlag{
					Name:    "tcp-target",
					Usage:   "websocket server to forward tcp requests to",
					Sources: cli.NewValueSourceChain(cli.EnvVar("TCP_TARGET")),
				},
				&cli.StringFlag{
					Name:    "ws-address",
					Usage:   "address to bind to for websocket requests",
					Sources: cli.NewValueSourceChain(cli.EnvVar("WS_ADDRESS")),
				},
				&cli.StringFlag{
					Name:    "auth",
					Usage:   "auth string to forward to websocket and check for in incoming websocket requests",
					Sources: cli.NewValueSourceChain(cli.EnvVar("AUTH")),
				},
			},
			Action: func(ctx context.Context, c *cli.Command) error {
				eg, ctx := errgroup.WithContext(ctx)

				tcpAddress := c.String("tcp-address")
				tcpTarget := c.String("tcp-target")
				wsAddress := c.String("ws-address")
				authString := c.String("auth")

				if tcpAddress != "" {
					if tcpTarget == "" {
						log.Error().Msg("you need to provide `--tcp-target` flag if using `--tcp-address`")
						return fmt.Errorf("") // value is not used anyway
					}

					eg.Go(func() error {
						err := tcpServer.Start(ctx, tcpAddress, tcpTarget, authString)
						if err != nil {
							return fmt.Errorf("error in tcp server: %w", err)
						}
						return nil
					})
				}

				if wsAddress != "" {
					eg.Go(func() error {
						err := wsServer.Start(ctx, wsAddress, authString)
						if err != nil {
							return fmt.Errorf("error in websocket server: %w", err)
						}
						return nil
					})
				}

				if err := eg.Wait(); err != nil {
					log.Err(err).Msg("application error")
					return err
				}

				return nil
			},
		},
	},
}

func main() {
	godotenv.Load()

	log.Logger = log.Logger.Output(zerolog.NewConsoleWriter()).Level(zerolog.DebugLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	if err := cmd.Run(ctx, os.Args); err != nil {
		os.Exit(1)
	}
}
