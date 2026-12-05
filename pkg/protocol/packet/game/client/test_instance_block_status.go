package client

import "github.com/KonjacBot/minego/v3/pkg/mc/chat"

//codec:gen
type TestInstanceBlockStatus struct {
	Status  chat.Message
	HasSize bool
	//opt:optional:HasSize
	SizeX float64
	//opt:optional:HasSize
	SizeY float64
	//opt:optional:HasSize
	SizeZ float64
}
