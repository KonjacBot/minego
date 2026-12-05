package component

import (
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type WritableBookContent struct {
	Pages []WritableBookPage
}

//codec:gen
type WritableBookPage struct {
	RawContent      string `mc:"String"`
	FilteredContent pk.Option[pk.String, *pk.String]
}

func (*WritableBookContent) ID() string {
	return "minecraft:writable_book_content"
}
