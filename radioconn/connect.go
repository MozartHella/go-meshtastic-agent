package radioconn

import (
	"github.com/lmatte7/gomesh"
)

func Connect() error {

	radio := gomesh.Radio{}
	errConRad := radio.Init("/dev/cu.usbserial-0001")

	if errConRad != nil {
		return errConRad
	}
	
	defer radio.Close()
	return nil
}
