package main

import (
	"context"
	"github.com/joho/godotenv"
	_ "modernc.org/sqlite"
	"os"
	"os/signal"
	"syscall"

	"wm-01-12/api/http"
	"wm-01-12/internal/config"
	"wm-01-12/internal/repository"
	"wm-01-12/internal/service"
	"wm-01-12/internal/storage"
	"wm-01-12/internal/tasks"
	"wm-01-12/pkg/logger"
)

func main() {
	ctx := context.Background()

	// 1. Load config
	_ = godotenv.Load()
	cfg := config.Load()

	// 2. Logger
	log := logger.New(cfg.App.Env, cfg.Log.Level)
	defer log.Sync()

	// 3. Init SQLite
	db, err := storage.InitSQLite(cfg.DB.SQLitePath)
	if err != nil {
		log.Fatalw("failed to init sqlite", "error", err)
	}
	defer db.Close()

	// 4. Run migrations
	if err := storage.Migrate(db); err != nil {
		log.Fatalw("failed to migrate sqlite", "error", err)
	}

	// 5. Init repo & service
	repo := repository.New(db)
	runner := tasks.NewRunner(repo, log, cfg.Tasks.WorkerCount)
	svc := service.New(repo, runner)

	// 6. Restore unfinished tasks
	pending, _ := repo.LoadPendingTasks(ctx)
	log.Infof("Restored %d pending tasks", len(pending))

	// 7. Start task-runner
	go runner.Run(ctx, pending)

	// 8. Start HTTP server
	handlers := http.NewHandlers(svc, log)
	router := http.NewRouter(handlers)
	srv := http.NewServer(router, cfg.App.PortHTTP, cfg)

	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalw("http server failed", "error", err)
		}
	}()
	log.Infof("HTTP running on %s", cfg.App.PortHTTP)

	// 9. Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down...")

	// 10. Stop http
	_ = srv.Shutdown(context.Background())

	log.Info("stopped cleanly")
}
