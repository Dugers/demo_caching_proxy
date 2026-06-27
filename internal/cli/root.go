package cli

import (
	"fmt"
	"net/url"
	"time"

	"github.com/spf13/cobra"
)

type App interface {
	Run(origin string, port int, ttl, timeout time.Duration) error
}

func New(app App) *cobra.Command {
	root := &cobra.Command{
		Use:           "caching-proxy",
		Short:         "Caching reverse proxy",
		SilenceErrors: true,
	}
	root.AddCommand(newServeCommand(app))
	return root
}

func newServeCommand(app App) *cobra.Command {
	var (
		port    int
		origin  string
		ttl     time.Duration
		timeout time.Duration
	)

	cmd := &cobra.Command{
		Use:          "serve",
		Short:        "Start the caching reverse proxy server",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if port < 1 || port > 65535 {
				return fmt.Errorf("invalid port: must be in [1, 65535]")
			}
			if err := checkURL(origin); err != nil {
				return err
			}
			if ttl <= 0 {
				return fmt.Errorf("invalid ttl: must be positive")
			}
			if timeout <= 0 {
				return fmt.Errorf("invalid timeout: must be positive")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.Run(origin, port, ttl, timeout)
		},
	}

	cmd.Flags().IntVar(&port, "port", 0, "Port to listen on")
	cmd.Flags().StringVar(&origin, "origin", "", "Origin base URL")
	cmd.Flags().DurationVar(&ttl, "ttl", 60*time.Second, "Cache entry TTL (e.g. 60s, 5m)")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second, "Origin request timeout (e.g. 10s)")

	_ = cmd.MarkFlagRequired("port")
	_ = cmd.MarkFlagRequired("origin")

	return cmd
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
