package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type Trim struct {
	TrimMaterial pk.OptID[TrimMaterial, *TrimMaterial]
	TrimPattern  pk.OptID[TrimPattern, *TrimPattern]
}

//codec:gen
type TrimMaterial struct {
	Suffix      string
	Overrides   []TrimOverride
	Description chat.Message
}

//codec:gen
type TrimOverride struct {
	MaterialType      pk.Identifier
	OverrideAssetName string
}

//codec:gen
type TrimPattern struct {
	AssetName   string
	Description chat.Message
	Decal       bool
}

func (*Trim) ID() string {
	return "minecraft:trim"
}
