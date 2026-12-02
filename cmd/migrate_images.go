package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
)

var (
	moveImagesTo     string
	moveImagesFrom   string
	moveImagesDryRun bool
	moveImagesLimit  int
)

// migrateImagesCmd moves the bytes of images between the database, a directory and a bucket
var migrateImagesCmd = &cobra.Command{
	Use:   "migrate-images",
	Short: "Move stored images to the configured storage backend",
	Long: `Moves the bytes of images and attachments kept in the database, or in another storage backend, to where new ones
are kept: the backend set by storage.backend, or the one given with --to.

Each image is moved on its own, so the command can be stopped and run again, and it can be run while the app is.
Use --dry-run first to see how many images and bytes would be moved. The database reclaims the space of images
that were moved out of it when it is vacuumed, as it does for any rows it changes.`,
	Example: `  thunderdome migrate-images --dry-run
  thunderdome migrate-images --to s3 --from database
  thunderdome migrate-images --to filesystem --from s3 --limit 1000`,
	Args: cobra.NoArgs,
	Run:  runMigrateImages,
}

func init() {
	RootCmd.AddCommand(migrateImagesCmd)
	migrateImagesCmd.Flags().StringVar(&moveImagesTo, "to", "", "where to move images: filesystem or s3 (default: storage.backend)")
	migrateImagesCmd.Flags().StringVar(&moveImagesFrom, "from", "", "only move images kept in database, filesystem or s3 (default: all that are elsewhere)")
	migrateImagesCmd.Flags().BoolVar(&moveImagesDryRun, "dry-run", false, "count what would be moved and move nothing")
	migrateImagesCmd.Flags().IntVar(&moveImagesLimit, "limit", 0, "move at most this many images (default: all)")
}

func runMigrateImages(cmd *cobra.Command, _ []string) {
	zlog, _ := zap.NewProduction(zap.Fields(zap.String("version", RootCmd.Version)))
	defer func() { _ = zlog.Sync() }()
	logger := otelzap.New(zlog)

	if err := moveImages(cmd, logger); err != nil {
		cmd.PrintErrln("error:", err)
		_ = zlog.Sync()
		os.Exit(1)
	}
}

func moveImages(cmd *cobra.Command, logger *otelzap.Logger) error {
	c := config.InitConfig(logger)
	if err := c.CheckStartup(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	target := moveImagesTo
	if target == "" {
		target = c.Storage.Backend
	}
	if target != storage.Filesystem && target != storage.S3 {
		return errors.New("choose where to move images with --to filesystem or --to s3, or set storage.backend to one of them")
	}

	// stopped by Ctrl-C between images, which leaves every image either moved or where it was
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := storage.New(ctx, c.Storage, nil)
	if err != nil {
		return fmt.Errorf("storage: %w", err)
	}

	// connects without migrating or resetting anything, as the app may be running
	d := db.New(c.Admin.Email, &db.Config{
		Host:            c.Db.Host,
		Port:            c.Db.Port,
		User:            c.Db.User,
		Password:        c.Db.Pass,
		Name:            c.Db.Name,
		SSLMode:         c.Db.Sslmode,
		AESHashkey:      c.Config.AesHashkey,
		MaxIdleConns:    c.Db.MaxIdleConns,
		MaxOpenConns:    c.Db.MaxOpenConns,
		ConnMaxLifetime: c.Db.ConnMaxLifetime,
	}, logger, false)

	var columns int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = 'thunderdome' AND table_name = 'project_image' AND column_name = 'storage'`,
	).Scan(&columns); err != nil {
		return fmt.Errorf("check the database: %w", err)
	}
	if columns == 0 {
		return errors.New("the database hasn't been migrated for this version, run `migrate up` or start the app first")
	}

	out := cmd.OutOrStdout()
	verb := "Moved"
	if moveImagesDryRun {
		verb = "Would move"
		_, _ = fmt.Fprintln(out, "Dry run: nothing is changed.")
	}
	mover := &storage.Mover{
		DB: d.DB, Store: store, Logger: logger,
		Progress: func(table string, report storage.MoveReport) {
			if n := report.Moved + report.Failed; n%100 == 0 {
				_, _ = fmt.Fprintf(out, "%s: %d files looked at, %d failed\n", table, n, report.Failed)
			}
		},
	}

	report, err := mover.Move(ctx, storage.MoveOptions{
		To: target, From: moveImagesFrom, DryRun: moveImagesDryRun, Limit: moveImagesLimit,
	})
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "%s %d images (%s) to %s.\n", verb, report.Moved, humanBytes(report.Bytes), target)
	if report.Stopped {
		_, _ = fmt.Fprintln(out, "Stopped before all were looked at, run it again to carry on.")
	}
	if report.Failed > 0 {
		return fmt.Errorf("%d files could not be moved and were left where they were, see the log for each", report.Failed)
	}

	return nil
}

// humanBytes is a size as people read it
func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value, exp := float64(n), 0
	for value >= unit && exp < 4 {
		value /= unit
		exp++
	}

	return fmt.Sprintf("%.1f %ciB", value, "KMGT"[exp-1])
}
