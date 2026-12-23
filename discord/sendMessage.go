package discord

import (
	"bytes"
	"encoding/json"
	"net/http"

	log "github.com/rs/zerolog/log"
)

type Payload struct {
	Content string `json:"content,omitempty"`
}

func sendMessageToWebhook() error {
	body, err := json.Marshal(Payload{Content: "Hello from Go! 🐹"})
	if err != nil {
		log.Error().Msgf("An error has occured: %s", err)
	}

	var resp *http.Response
	for i := range maxErrorsAllowed {
		var errPost error
		resp, errPost = http.Post(webhookUrl, "application/json", bytes.NewReader(body))
		if errPost != nil {
			log.Error().Msgf("An error has occured: %s", err)
			if i == maxErrorsAllowed-1 {
				return errPost
			}
		}
		break
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		log.Debug().Msgf("Message sended on discord")
	} else {
		log.Error().Msgf("Failed to send message on discord: %s", resp.Status)
	}

	return nil
}
