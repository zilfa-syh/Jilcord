package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type VoiceSignal struct {
	RecipientID    int64  `json:"-"`
	SenderID       int64  `json:"sender_id,string"`
	ConversationID int64  `json:"conversation_id,string"`
	CallID         string `json:"call_id"`
	Kind           string `json:"kind"`
	SDP            string `json:"sdp"`
}

func (e VoiceSignal) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.RecipientID))}
}

func (VoiceSignal) BroadcastAs() string { return "voice.signal" }

// SDP contains network details. Keep it out of the log driver and job queue.
func (VoiceSignal) BroadcastVia() string { return "reverb" }
func (VoiceSignal) BroadcastNow() bool   { return true }

type RoomSignal struct {
	RecipientID   int64  `json:"-"`
	SenderID      int64  `json:"sender_id,string"`
	ChannelID     int64  `json:"channel_id,string"`
	SessionID     string `json:"session_id"`
	TargetSession string `json:"target_session"`
	Kind          string `json:"kind"`
	SDP           string `json:"sdp"`
}

func (e RoomSignal) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.RecipientID))}
}

func (RoomSignal) BroadcastAs() string  { return "room.signal" }
func (RoomSignal) BroadcastVia() string { return "reverb" }
func (RoomSignal) BroadcastNow() bool   { return true }
