package inventory

import "github.com/KonjacBot/minego/v2/pkg/mc/chat"

type ContainerOpenEvent struct {
	WindowID int32
	Type     int32
	Title    chat.Message
}
