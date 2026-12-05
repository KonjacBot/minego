package block

func IsAir(s StateID) bool {
	return Flags(s)&FlagAir != 0
}

func IsAirBlock(b Block) bool {
	switch b.(type) {
	case Air, CaveAir, VoidAir:
		return true
	default:
		return false
	}
}
