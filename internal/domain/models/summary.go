package models

type Summary struct {
	User        User   `json:"user"`
	HasAccess   bool   `json:"has_access"`
	MemoryChunk string `json:"memory,omitempty"`
}