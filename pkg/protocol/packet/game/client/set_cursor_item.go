package client

import (
	"github.com/KonjacBot/minego/v3/pkg/protocol/slot"
)

//codec:gen
type SetCursorItem struct {
	CarriedItem slot.Slot
}
