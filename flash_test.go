package gomix

import "testing"

func TestTakeFlashMessagesKeepsTheirOrderAndLevel(t *testing.T) {
	session := &Session{values: SessionValues{}}
	flashing := &Flashing{session: session}
	flashing.Info("one").Warning("two")
	messages, _ := flashMessages.TakeIn(session)
	if len(messages) != 2 || messages[0] != (FlashMessage{Level: FlashInfo, Text: "one"}) || messages[1].Level != FlashWarning {
		t.Errorf("messages = %+v", messages)
	}
}
