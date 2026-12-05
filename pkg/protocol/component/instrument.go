package component

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/chat"
	"github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

//codec:gen
type Instrument struct {
	Instrument packet.OptID[InstrumentData, *InstrumentData]
}

//codec:gen
type InstrumentData struct {
	SoundEvent  packet.OptID[SoundEvent, *SoundEvent]
	SoundRange  float32
	Range       float32
	Description chat.Message
}

func (*Instrument) ID() string {
	return "minecraft:instrument"
}
