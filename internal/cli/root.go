package cli

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

type App interface {
	Run(origin string, port, ttl, timeout int) error
}

func checkURL(origin string) error {
	u, err := url.Parse(origin)
	if err != nil {
		return fmt.Errorf("invalid origin url: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("origin must use http or https")
	}

	if u.Host == "" {
		return fmt.Errorf("origin must include host")
	}
	return nil
}

func New(app App) *cobra.Command {
	var port, ttl, timeout int
	var origin string

	cmd := cobra.Command{
		Use:   "caching-proxy",
		Short: "Proxy for caching your queries",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if port < 1 || port > 65535 {
				return fmt.Errorf("invalid port")
			}
			if err := checkURL(origin); err != nil {
				return err
			}
			if ttl <= 0 || ttl > 86400 {
				return fmt.Errorf("invalid ttl")
			}
			if timeout <= 0 || timeout > 100 {
				return fmt.Errorf("invalid timeout")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.Run(origin, port, ttl, timeout)
		},
		SilenceErrors: true,
	}

	cmd.Flags().IntVar(&port, "port", 0, "Port")
	cmd.Flags().StringVar(&origin, "origin", "", "Origin URL")
	cmd.Flags().IntVar(&ttl, "ttl", 60, "Cache TTL (sec)")
	cmd.Flags().IntVar(&timeout, "timeout", 10, "Timeout for request to origin (sec)")

	_ = cmd.MarkFlagRequired("port")
	_ = cmd.MarkFlagRequired("origin")

	return &cmd
}
