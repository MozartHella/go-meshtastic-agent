package ficheroprinter

import (
	"os/exec"
	"path/filepath"

	log "github.com/rs/zerolog/log"
)

func ptdrCRigolo(message string) {
	dossier := "/Users/hugom/Desktop/go-meshtastic-agent/fichero-printer"

	cmd := exec.Command(filepath.Join(dossier, ".venv", "bin", "fichero"), "text", message)
	cmd.Dir = dossier // Equivalent to the "cd" command

	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Error().Err(err).Msgf("fichero a échoué : %s", out)
		return
	}
	log.Info().Msgf("fichero :\n%s", out)
}
