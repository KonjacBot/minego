package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type NoteBlockSound struct {
	Sound packet.Identifier
}

func (*NoteBlockSound) ID() string {
	return "minecraft:note_block_sound"
}
