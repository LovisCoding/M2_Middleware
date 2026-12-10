package internal

// @title        middleware/notifier
// @version      1.0.0
// @description  Notifier of the technology-watch pipeline: manages subscriptions and sends the
// @description  enriched articles (NATS subject ARTICLES.enriched) to the matching channels.
// @description  Errors follow RFC 9457 (application/problem+json).

// @schemes   http
// @BasePath  /
