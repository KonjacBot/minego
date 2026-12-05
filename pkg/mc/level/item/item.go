package item

import (
	_ "embed"

	"github.com/KonjacBot/minego/v2/pkg/mc/level/block"
)

type Item interface {
	ID() ID
	Name() string
}

type BlockItem interface {
	Block() block.Block
}

// This file stores all possible block states into a TAG_List with gzip compressed.
//
//go:generate go run ./generator/main.go
type ID int
