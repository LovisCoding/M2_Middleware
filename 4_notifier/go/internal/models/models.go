package models

import (
	"time"

	"github.com/google/uuid"
)

// Health is the body of GET /health
type Health struct {
	Status   string `json:"status" example:"ok"`
	Nats     string `json:"nats" example:"connected"`
	Taxonomy string `json:"taxonomy" example:"known"`
}

// Subscription
// Who wants which articles (tags, categories), and where to send them (channel + target).
// LastSentAt and LastError are read-only: only the notifier fills them.
type Subscription struct {
	Id              *uuid.UUID `json:"id" example:"5c40b0b5-5dce-45cd-815f-a2d36252ec83"`
	Label           string     `json:"label" example:"Veille IA - équipe 3"`
	Channel         string     `json:"channel" example:"discord"`
	Target          string     `json:"target" example:"https://discord.com/api/webhooks/..."`
	Tags            []string   `json:"tags" example:"ai,security"`
	Categories      []string   `json:"categories" example:""`
	IncludeDegraded bool       `json:"include_degraded" example:"true"`
	Enabled         bool       `json:"enabled" example:"true"`
	CreatedAt       time.Time  `json:"created_at" format:"date-time" example:"2026-09-17T10:00:00Z"`
	LastSentAt      *time.Time `json:"last_sent_at" format:"date-time" example:"2026-09-17T10:05:00Z"`
	LastError       *string    `json:"last_error" example:"discord answered 404: Unknown Webhook"`
}

// SubscriptionInput
// What a client can write, in POST and PUT. The read-only fields are not here, so a client cannot set them.
// Enabled is a pointer to tell "not given" (defaults to true) from "false".
type SubscriptionInput struct {
	Label           string   `json:"label" example:"Veille IA - équipe 3"`
	Channel         string   `json:"channel" example:"discord"`
	Target          string   `json:"target" example:"https://discord.com/api/webhooks/..."`
	Tags            []string `json:"tags" example:"ai,security"`
	Categories      []string `json:"categories" example:""`
	IncludeDegraded bool     `json:"include_degraded" example:"true"`
	Enabled         *bool    `json:"enabled" example:"true"`
}

// SubscriptionFilter
// Optional filters of GET /subscriptions. A nil field means "no filter".
type SubscriptionFilter struct {
	Channel *string
	Enabled *bool
}

// Delivery
// An article already sent to a subscription. Internal: never exposed by the API.
type Delivery struct {
	SubscriptionId uuid.UUID
	ArticleId      uuid.UUID
	SentAt         time.Time
}

// Taxonomy
// The only tags and categories an article can have, and so a subscription can ask for.
// Published by the Analyzer in the NATS KV store (bucket TAXONOMY, key taxonomy).
type Taxonomy struct {
	Tags       []string `json:"tags"`
	Categories []string `json:"categories"`
}

// EnrichedArticle
// Received through NATS on ARTICLES.enriched: the article published by the Ingestor, with its analysis.
type EnrichedArticle struct {
	Article    Article    `json:"article"`
	Summary    string     `json:"summary"`
	EnrichedAt *time.Time `json:"enriched_at"`
	Tags       []string   `json:"tags"`
	Category   string     `json:"category"`
	Analyzer   Analyzer   `json:"analyzer"`
}

// Article as published by the Ingestor. Nullable fields (author, dates) are pointers or may stay empty.
type Article struct {
	Id             uuid.UUID  `json:"id"`
	SourceId       string     `json:"source_id"`
	SourceName     string     `json:"source_name"`
	Url            string     `json:"url"`
	CanonicalUrl   string     `json:"canonical_url"`
	Title          string     `json:"title"`
	Author         *string    `json:"author"`
	PublishedAt    *time.Time `json:"published_at"`
	FetchedAt      *time.Time `json:"fetched_at"`
	ContentExcerpt string     `json:"content_excerpt"`
	Lang           string     `json:"lang"`
}

// Analyzer describes how the article was analyzed. Degraded: analyzed without AI (the LLM was unreachable).
type Analyzer struct {
	Backend       string `json:"backend"`
	Model         string `json:"model"`
	DurationMs    int64  `json:"duration_ms"`
	PromptVersion string `json:"prompt_version"`
	Degraded      bool   `json:"degraded"`
}
