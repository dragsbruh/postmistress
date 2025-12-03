package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/dragsbruh/postmistress/internal/api"
	"github.com/dragsbruh/postmistress/internal/server"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v3"
)

var cmd = cli.Command{
	Name:  "postmistress",
	Usage: "tcp proxy for mailservers",
	Commands: []*cli.Command{
		{
			Name: "serve",
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:     "mail-address",
					Usage:    "address to bind to for mails",
					Required: true,
					Sources:  cli.NewValueSourceChain(cli.EnvVar("MAIL_ADDRESS")),
				},
				&cli.StringFlag{
					Name:     "websocket",
					Usage:    "websocket server to forward requests to",
					Required: true,
					Sources:  cli.NewValueSourceChain(cli.EnvVar("WEBSOCKET")),
				},
				&cli.StringFlag{
					Name:    "auth",
					Usage:   "authorization string to forward",
					Sources: cli.NewValueSourceChain(cli.EnvVar("AUTHORIZATION")),
				},
				&cli.StringFlag{
					Name:    "api-address",
					Usage:   "address to bind to for api requests",
					Sources: cli.NewValueSourceChain(cli.EnvVar("API_ADDRESS")),
				},
				&cli.BoolFlag{
					Name:    "test",
					Usage:   "enable test endpoint",
					Value:   false,
					Sources: cli.NewValueSourceChain(cli.EnvVar("ENABLE_TEST")),
				},
			},
			Action: func(ctx context.Context, c *cli.Command) error {
				wg := sync.WaitGroup{}
				defer wg.Wait()

				wg.Add(1)
				go func() {
					err := api.Start(ctx, &wg, c.String("api-address"), c.String("auth"), c.Bool("test"))
					if err != nil {
						log.Err(err).Msg("error in api server")
					}
				}()

				wg.Add(1)
				go func() {
					err := server.Start(ctx, &wg, c.String("mail-address"), c.String("websocket"), c.String("auth"))
					if err != nil {
						log.Err(err).Msg("error in mail bind server")
					}
				}()

				return nil
			},
		},
	},
}

func main() {
	godotenv.Load()

	log.Logger = log.Logger.Output(zerolog.NewConsoleWriter())

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	cmd.Run(ctx, os.Args)
}
