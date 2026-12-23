package radioconn

import (
	"github.com/lmatte7/gomesh"
)

var (
	Radio gomesh.Radio
)

// Connect to the radio via USB Serial
func Connect(radioPath string) error {

	errConRad := Radio.Init(radioPath)

	if errConRad != nil {
		return errConRad
	}

	return nil
}
