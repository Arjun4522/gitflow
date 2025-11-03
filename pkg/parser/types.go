package parser

import (
	"fmt"
	"net"
	"time"
)

// FlowID represents a unique identifier for a network flow
// Typically a 5-tuple: srcIP, dstIP, srcPort, dstPort, protocol
type FlowID struct {
	SrcIP   net.IP
	DstIP   net.IP
	SrcPort uint16
	DstPort uint16
	Proto   uint8 // IP protocol number
}

// String returns a string representation of the flow ID
func (f *FlowID) String() string {
	return f.SrcIP.String() + ":" + fmt.Sprintf("%d", f.SrcPort) + "->" +
		f.DstIP.String() + ":" + fmt.Sprintf("%d", f.DstPort) + " (" + fmt.Sprintf("%d", f.Proto) + ")"
}

// Packet represents a parsed network packet with metadata
type Packet struct {
	FlowID      FlowID
	Timestamp   time.Time
	RawData     []byte
	EthHeader   *EthHeader
	IPHeader    *IPHeader
	TCPHeader   *TCPHeader
	UDPHeader   *UDPHeader
	Payload     []byte
	PayloadType PayloadType
}

// EthHeader represents an Ethernet header
type EthHeader struct {
	DstMAC net.HardwareAddr
	SrcMAC net.HardwareAddr
	Type   uint16
}

// IPHeader represents an IP header
type IPHeader struct {
	Version    uint8
	IHL        uint8
	TOS        uint8
	Length     uint16
	ID         uint16
	Flags      uint8
	FragOffset uint16
	TTL        uint8
	Protocol   uint8
	Checksum   uint16
	SrcIP      net.IP
	DstIP      net.IP
}

// TCPHeader represents a TCP header
type TCPHeader struct {
	SrcPort    uint16
	DstPort    uint16
	SeqNum     uint32
	AckNum     uint32
	DataOffset uint8
	Flags      uint16
	Window     uint16
	Checksum   uint16
	Urgent     uint16
}

// UDPHeader represents a UDP header
type UDPHeader struct {
	SrcPort  uint16
	DstPort  uint16
	Length   uint16
	Checksum uint16
}

// PayloadType represents the type of payload in a packet
type PayloadType string

const (
	PayloadUnknown PayloadType = "unknown"
	PayloadJSON    PayloadType = "json"
	PayloadXML     PayloadType = "xml"
	PayloadText    PayloadType = "text"
	PayloadBinary  PayloadType = "binary"
	PayloadHTTP    PayloadType = "http"
	PayloadDNS     PayloadType = "dns"
	PayloadTLS     PayloadType = "tls"
)
