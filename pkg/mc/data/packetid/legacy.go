package packetid

// Packet ids kept under their protocol names for callers that still use them.

// Login Clientbound
//
// Deprecated: Legacy name, might be removed in future version
const (
	LoginDisconnect        = ClientboundLoginLoginDisconnect
	LoginEncryptionRequest = ClientboundLoginHello
	LoginSuccess           = ClientboundLoginLoginFinished
	LoginCompression       = ClientboundLoginLoginCompression
	LoginPluginRequest     = ClientboundLoginCustomQuery

	ClientboundLoginDisconnect        = ClientboundLoginLoginDisconnect
	ClientboundLoginEncryptionRequest = ClientboundLoginHello
	ClientboundLoginSuccess           = ClientboundLoginLoginFinished
	ClientboundLoginCompression       = ClientboundLoginLoginCompression
	ClientboundLoginPluginRequest     = ClientboundLoginCustomQuery
)

// Login Serverbound
//
// Deprecated: Legacy name, might be removed in future version
const (
	LoginStart              = ServerboundLoginHello
	LoginEncryptionResponse = ServerboundLoginKey
	LoginPluginResponse     = ServerboundLoginCustomQueryAnswer

	ServerboundLoginStart              = ServerboundLoginHello
	ServerboundLoginEncryptionResponse = ServerboundLoginKey
	ServerboundLoginPluginResponse     = ServerboundLoginCustomQueryAnswer
	ServerboundLoginAcknowledged       = ServerboundLoginLoginAcknowledged
)

// Status Clientbound
//
// Deprecated: Legacy name, might be removed in future version
const (
	StatusResponse     = ClientboundStatusStatusResponse
	StatusPongResponse = ClientboundStatusPongResponse

	ClientboundStatusResponse = ClientboundStatusStatusResponse
)

// Status Serverbound
//
// Deprecated: Legacy name, might be removed in future version
const (
	StatusRequest     = ServerboundStatusStatusRequest
	StatusPingRequest = ServerboundStatusPingRequest

	ServerboundStatusRequest = ServerboundStatusStatusRequest
)
