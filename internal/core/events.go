package core

import "time"

type Event struct {
	Name      string                 `json:"name"`
	Timestamp time.Time              `json:"timestamp"`
	Payload   map[string]interface{} `json:"payload,omitempty"`
}

func NewEvent(name string, payload map[string]interface{}) Event {
	return Event{
		Name:      name,
		Timestamp: time.Now().UTC(),
		Payload:   payload,
	}
}
