package main

import (
	"context"
	"errors"
	"middleware/notifier/internal/consumer"
	"middleware/notifier/internal/controllers/health"
	"middleware/notifier/internal/controllers/subscriptions"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/repositories/channels"
	"middleware/notifier/internal/services/taxonomy"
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

	registerChannels()
	server := startServer(port)
	go startMessaging(ctx, helpers.GetEnv("NATS_URL", "nats://localhost:4222"))

	<-ctx.Done()
	logrus.Info("stopping : finishing the requests in progress, then closing NATS and the database")
	stopServer(server)
	helpers.CloseNats()
	helpers.CloseDB()
}

// startServer
// Starts the HTTP server in the background and hands it back, so that main can stop it.
func startServer(port string) *http.Server {
	r := chi.NewRouter()

	r.NotFound(helpers.NotFound)
	r.MethodNotAllowed(helpers.MethodNotAllowed)

	r.Get("/health", health.GetHealth) // GET /health

	r.Route("/subscriptions", func(r chi.Router) { // route /subscriptions
		r.Get("/", subscriptions.GetSubscriptions)  // GET /subscriptions?channel=...&enabled=...
		r.Post("/", subscriptions.PostSubscription) // POST /subscriptions
		r.Route("/{id}", func(r chi.Router) {       // route /subscriptions/{id}
			r.Use(subscriptions.Context)                        // parses {id} into the request context
			r.Get("/", subscriptions.GetSubscription)           // GET /subscriptions/{id}
			r.Put("/", subscriptions.PutSubscription)           // PUT /subscriptions/{id}
			r.Delete("/", subscriptions.DeleteSubscription)     // DELETE /subscriptions/{id}
			r.Post("/test", subscriptions.PostSubscriptionTest) // POST /subscriptions/{id}/test
		})
	})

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

// startMessaging
// Everything that needs NATS, in the background: the HTTP API is served even while NATS is unreachable.
func startMessaging(ctx context.Context, natsUrl string) {
	if err := helpers.ConnectNats(ctx, natsUrl); err != nil {
		return // ctx cancelled: the notifier is stopping
	}
	if err := helpers.CreateArticlesStream(ctx); err != nil {
		logrus.Fatalf("cannot create the stream ARTICLES : %s", err.Error())
	}

	go taxonomy.Run(ctx)
	go consumer.Run(ctx)
}

// registerChannels
// Makes the channels available, with their configuration from the environment.
// A channel that is not configured is not registered: a subscription asking for it is refused.
func registerChannels() {
	httpClient := &http.Client{Timeout: 10 * time.Second}

	channels.Register(channels.NewDiscord(httpClient))
	channels.Register(channels.NewMail(
		helpers.GetEnv("SMTP_HOST", "localhost"),
		helpers.GetEnv("SMTP_PORT", "1025"),
		helpers.GetEnv("NOTIFIER_MAIL_FROM", "veille@example.org"),
	))

	telegramToken, err := helpers.GetSecret("TELEGRAM_BOT_TOKEN")
	if err != nil {
		logrus.Warnf("telegram disabled : cannot read its token : %s", err.Error())
	} else if telegramToken == "" {
		logrus.Warn("telegram disabled : TELEGRAM_BOT_TOKEN (or TELEGRAM_BOT_TOKEN_FILE) is not set")
	} else {
		channels.Register(channels.NewTelegram(httpClient, telegramToken))
	}

	logrus.Infof("channels available : %v", channels.Names())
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

	err = helpers.CreateTables()
	if err != nil {
		logrus.Fatalf("could not create tables : %s", err.Error())
	}
}
