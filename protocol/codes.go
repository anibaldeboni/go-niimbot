package protocol

type RequestCode byte
type InfoKey byte

const (
	GetInfo         RequestCode = 64
	GetRFID         RequestCode = 26
	Heartbeat       RequestCode = 220
	SetLabelType    RequestCode = 35
	SetLabelDensity RequestCode = 33
	StartPrint      RequestCode = 1
	EndPrint        RequestCode = 243
	StartPagePrint  RequestCode = 3
	EndPagePrint    RequestCode = 227
	AllowPrintClear RequestCode = 32
	SetDimension    RequestCode = 19
	SetQuantity     RequestCode = 21
	GetPrintStatus  RequestCode = 163
)

const RasterLinePacketType byte = 0x85

const (
	HeaderA byte = 0x55
	HeaderB byte = 0x55
	FooterA byte = 0xaa
	FooterB byte = 0xaa
)

const (
	InfoDensity          InfoKey = 1
	InfoPrintSpeed       InfoKey = 2
	InfoLabelType        InfoKey = 3
	InfoLanguageType     InfoKey = 6
	InfoAutoShutdownTime InfoKey = 7
	InfoDeviceType       InfoKey = 8
	InfoSoftVersion      InfoKey = 9
	InfoBattery          InfoKey = 10
	InfoDeviceSerial     InfoKey = 11
	InfoHardVersion      InfoKey = 12
)

func ResponseCode(req RequestCode, offset byte) byte {
	return byte(req) + offset
}
