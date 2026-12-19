package types

type ClientEventType string

const (
	ClientStop  ClientEventType = "stop"
	ClientStart ClientEventType = "start"
)

type ClientNotification struct {
	ClientId string          `json:"client_id"`
	Event    ClientEventType `json:"client_event"`
}
