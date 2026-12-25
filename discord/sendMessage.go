package discord

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mozarthella/go-meshtastic-agent/radioconn"
	"net/http"
	"net/url"
	"time"

	log "github.com/rs/zerolog/log"
)

type Payload struct {
	Content         string           `json:"content"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitempty"`
}

type AllowedMentions struct {
	Parse []string `json:"parse"`
}

var client = &http.Client{Timeout: requestTimeout}

// Posts a message to a Discord channel through its webhook, retrying a few times if it fails.
func SendMessageToWebhook(webhookURL string, content radioconn.MeshtasticMessage) error {
	body, err := json.Marshal(Payload{
		Content:         content.GenerateDiscordMessage(),
		AllowedMentions: &AllowedMentions{Parse: []string{}},
	})
	if err != nil {
		log.Error().Err(err).Msg("encodage JSON")
		return err
	}

	var lastErr error
	for attempt := 1; attempt <= maxErrorsAllowed; attempt++ {
		if attempt > 1 {
			time.Sleep(retryDelay)
		}

		lastErr = postOnce(webhookURL, body)
		if lastErr == nil {
			log.Debug().Msg("Message sended on discord")
			return nil
		}
		log.Warn().Err(lastErr).Msgf("webhook Discord, essai %d/%d", attempt, maxErrorsAllowed)
	}

	log.Error().Err(lastErr).Msgf("webhook Discord, %d échecs", maxErrorsAllowed)
	return lastErr
}

// Sends the message to the webhook a single time and reports whether Discord accepted it.
func postOnce(webhookURL string, body []byte) error {
	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return urlErr.Err
		}
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		log.Error().Msgf("Discord response : %s", resp.Status)
		return fmt.Errorf("%s", resp.Status)
	}
	return nil
}
