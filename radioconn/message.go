package radioconn

func SendMessage(message string) error {
	errSendMessage := Radio.SendTextMessage(message, 0, 0)
	if errSendMessage != nil {
		return errSendMessage
	}

	return nil
}
