package main

import (
	"context"
	"errors"
	"middleware/notifier/internal/controllers/health"
	"middleware/notifier/internal/helpers"
	_ "middleware/notifier/internal/models"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

func main() {
	port := helpers.GetEnv("NOTIFIER_PORT", "8083")

	logrus.SetLevel(logrus.DebugLevel)

	// SIGTERM + SIGINT are caught, which allows us to close everything
	ctx, stopListeningForSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopListeningForSignals()

	server := startServer(port)

	<-ctx.Done()
	logrus.Info("stopping : finishing the requests in progress, then closing the database")
	stopServer(server)
	helpers.CloseDB()
}

// startServer
// Starts the HTTP server in the background and hands it back, so that main can stop it.
func startServer(port string) *http.Server {
	r := chi.NewRouter()

	r.Get("/health", health.GetHealth) // GET /health

	server := &http.Server{Addr: ":" + port, Handler: r}

	go func() {
		// ListenAndServe always ends with an error; the one Shutdown causes is expected
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logrus.Fatalf("web server stopped : %s", err.Error())
		}
	}()

	logrus.Infof("Web server started. Now listening on *:%s", port)
	return server
}

// stopServer
// Stops server properly
func stopServer(server *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		logrus.Errorf("error while stopping the web server : %s", err.Error())
	}
}

// init is called before main: it opens the database and creates the tables
func init() {
	databasePath := helpers.GetEnv("NOTIFIER_DB_PATH", "notifier.db")

	err := helpers.OpenDB(databasePath)
	if err != nil {
		logrus.Fatalf("error while opening database : %s", err.Error())
	}

	// Tables are added in the next step (subscriptions, deliveries)
	schemes := []string{}

	for _, scheme := range schemes {
		if _, err := helpers.DB.Exec(scheme); err != nil {
			logrus.Fatalln("Could not generate table ! Error was : " + err.Error())
		}
	}
}
