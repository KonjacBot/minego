package component

import pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"

//codec:gen
type PiercingWeapon struct {
	DealsKnockback bool
	Dismounts      bool
	Sound          pk.Option[pk.OptID[SoundEvent, *SoundEvent], *pk.OptID[SoundEvent, *SoundEvent]]
	HitSound       pk.Option[pk.OptID[SoundEvent, *SoundEvent], *pk.OptID[SoundEvent, *SoundEvent]]
}

func (*PiercingWeapon) ID() string {
	return "minecraft:piercing_weapon"
}
