package main

import (
	"encoding/json"
	"testing"
)

func TestFlashStartInvalidFileSize(t *testing.T) {
	manager := &WebSocketManager{handlers: make(map[string]EventHandler)}
	manager.setupEventHandlers()

	for _, msgType := range []string{FlashStartMsg, MSBinStartMsg} {
		for _, size := range []string{"0", "-1"} {
			t.Run(msgType+"/"+size, func(t *testing.T) {
				conn := &WebSocketConnection{
					Manager:     manager,
					outgoingMsg: make(chan OutgoingEventMessage, 1),
				}
				conn.handleEvent(Event{
					Type:    msgType,
					Payload: json.RawMessage(`{"deviceID":"test","fileSize":` + size + `}`),
				})

				select {
				case reply := <-conn.outgoingMsg:
					if reply.event.Type != "incorrect-file-size" || reply.toAll {
						t.Errorf("ожидалась ошибка incorrect-file-size только для отправителя, получено %s, toAll=%t", reply.event.Type, reply.toAll)
					}
				default:
					t.Fatal("клиент не получил сообщение об ошибке")
				}
				if conn.IsBinChanBusySync() {
					t.Error("после отклонения файла канал передачи занят")
				}
			})
		}
	}
}
