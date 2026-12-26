package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"
	"github.com/open-quant-cn/quant-desk/server/common/config"
	"github.com/open-quant-cn/quant-desk/server/conf"
	"github.com/open-quant-cn/quant-desk/server/infra/db"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the local HTTP server",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		if err := conf.Load(cmd); err != nil {
			return err
		}
		databases := db.MustInit(&conf.Get().DB)
		defer func() {
			if err := databases.Close(); err != nil {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "close app database: %v\n", err)
			}
		}()

		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		server := conf.Get().Server
		addr := fmt.Sprintf("%s:%d", server.Host, server.Port)
		return newApp().Listen(addr, fiber.ListenConfig{GracefulContext: ctx})
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
	config.RegisterFlags(serveCmd, conf.DefaultServer())
}

func newApp() *fiber.App {
	app := fiber.New()
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	return app
}
