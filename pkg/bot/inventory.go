package bot

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/chat"
	"github.com/KonjacBot/minego/v3/pkg/mc/level/item"

	"github.com/KonjacBot/minego/v3/pkg/protocol/slot"
)

type Container interface {
	GetSlot(index int) slot.Slot
	Slots() []slot.Slot
	SlotCount() int
	FindEmpty() int16
	FindItem(itemID item.ID) int16
	Click(slot int16, mode int32, button int32) error
}

type InventoryHandler interface {
	Inventory() Container
	Container() Container
	CurrentContainerID() int32
	CurrentMenuType() int32
	CurrentMenuTitle() chat.Message
	Cursor() *slot.Slot
	Click(container int32, slot int16, mode int32, button int32) error
	Close()
}
