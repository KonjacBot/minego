package component

import (
	"github.com/KonjacBot/minego/v3/pkg/protocol/slot"
)

//codec:gen
type BundleContents struct {
	Items []slot.ItemStackTemplate
}

func (*BundleContents) ID() string {
	return "minecraft:bundle_contents"
}
