package discord

import (
	"context"

	log "github.com/rs/zerolog/log"
)

// Posts every message received on the queue to the webhook.
func Worker(ctx context.Context, webhookURL string, queue <-chan string) error {
	for {
		select {
		case <-ctx.Done():
			log.Debug().Msgf("func discord.Worker has recieved stop signal from ctx")
			return nil
		
		case content := <-queue:
			if err := SendMessageToWebhook(webhookURL, content); err != nil {
				log.Error().Msgf("Message not relayed to Discord: %s", err)
			}
		}
	}
}
