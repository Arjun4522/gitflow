package parser

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

// Parser is responsible for parsing network packets
type Parser struct{}

// NewParser creates a new packet parser
func NewParser() *Parser {
	return &Parser{}
}

// ParsePacket parses raw packet data into a structured Packet
func (p *Parser) ParsePacket(data []byte, timestamp int64) (*Packet, error) {
	packet := &Packet{
		Timestamp: time.Unix(timestamp, 0),
		RawData:   data,
	}

	if len(data) < 14 {
		return nil, fmt.Errorf("packet too short to contain Ethernet header")
	}

	// Parse Ethernet header
	err := p.parseEthHeader(packet)
	if err != nil {
		return nil, err
	}

	// Parse IP header
	err = p.parseIPHeader(packet)
	if err != nil {
		return nil, err
	}

	// Parse transport layer header (TCP/UDP)
	switch packet.IPHeader.Protocol {
	case 6: // TCP
		err = p.parseTCPHeader(packet)
		if err != nil {
			return nil, err
		}
	case 17: // UDP
		err = p.parseUDPHeader(packet)
		if err != nil {
			return nil, err
		}
	}

	// Extract payload
	p.extractPayload(packet)

	// Identify payload type
	packet.PayloadType = p.identifyPayloadType(packet.Payload)

	// Create flow ID
	packet.FlowID = FlowID{
		SrcIP:   packet.IPHeader.SrcIP,
		DstIP:   packet.IPHeader.DstIP,
		SrcPort: 0,
		DstPort: 0,
		Proto:   packet.IPHeader.Protocol,
	}

	// Set port numbers based on protocol
	if packet.TCPHeader != nil {
		packet.FlowID.SrcPort = packet.TCPHeader.SrcPort
		packet.FlowID.DstPort = packet.TCPHeader.DstPort
	} else if packet.UDPHeader != nil {
		packet.FlowID.SrcPort = packet.UDPHeader.SrcPort
		packet.FlowID.DstPort = packet.UDPHeader.DstPort
	}

	return packet, nil
}

// parseEthHeader parses the Ethernet header from a packet
func (p *Parser) parseEthHeader(packet *Packet) error {
	data := packet.RawData

	ethHeader := &EthHeader{
		DstMAC: net.HardwareAddr(data[0:6]),
		SrcMAC: net.HardwareAddr(data[6:12]),
	}

	// EtherType field
	ethHeader.Type = binary.BigEndian.Uint16(data[12:14])

	packet.EthHeader = ethHeader
	return nil
}

// parseIPHeader parses the IP header from a packet
func (p *Parser) parseIPHeader(packet *Packet) error {
	data := packet.RawData[14:] // Skip Ethernet header

	if len(data) < 20 {
		return fmt.Errorf("packet too short to contain IP header")
	}

	ipHeader := &IPHeader{
		Version:  data[0] >> 4,
		IHL:      data[0] & 0x0F,
		TOS:      data[1],
		Length:   binary.BigEndian.Uint16(data[2:4]),
		ID:       binary.BigEndian.Uint16(data[4:6]),
		Flags:    data[6] >> 5,
		TTL:      data[8],
		Protocol: data[9],
		Checksum: binary.BigEndian.Uint16(data[10:12]),
		SrcIP:    net.IP(data[12:16]),
		DstIP:    net.IP(data[16:20]),
	}

	// Fragment offset
	ipHeader.FragOffset = binary.BigEndian.Uint16(data[6:8]) & 0x1FFF

	packet.IPHeader = ipHeader
	return nil
}

// parseTCPHeader parses the TCP header from a packet
func (p *Parser) parseTCPHeader(packet *Packet) error {
	ipHeaderLen := int(packet.IPHeader.IHL) * 4
	data := packet.RawData[14+ipHeaderLen:] // Skip Ethernet + IP headers

	if len(data) < 20 {
		return fmt.Errorf("packet too short to contain TCP header")
	}

	tcpHeader := &TCPHeader{
		SrcPort:    binary.BigEndian.Uint16(data[0:2]),
		DstPort:    binary.BigEndian.Uint16(data[2:4]),
		SeqNum:     binary.BigEndian.Uint32(data[4:8]),
		AckNum:     binary.BigEndian.Uint32(data[8:12]),
		DataOffset: data[12] >> 4,
		Flags:      binary.BigEndian.Uint16(data[12:14]) & 0x1FF,
		Window:     binary.BigEndian.Uint16(data[14:16]),
		Checksum:   binary.BigEndian.Uint16(data[16:18]),
		Urgent:     binary.BigEndian.Uint16(data[18:20]),
	}

	packet.TCPHeader = tcpHeader
	return nil
}

// parseUDPHeader parses the UDP header from a packet
func (p *Parser) parseUDPHeader(packet *Packet) error {
	ipHeaderLen := int(packet.IPHeader.IHL) * 4
	data := packet.RawData[14+ipHeaderLen:] // Skip Ethernet + IP headers

	if len(data) < 8 {
		return fmt.Errorf("packet too short to contain UDP header")
	}

	udpHeader := &UDPHeader{
		SrcPort:  binary.BigEndian.Uint16(data[0:2]),
		DstPort:  binary.BigEndian.Uint16(data[2:4]),
		Length:   binary.BigEndian.Uint16(data[4:6]),
		Checksum: binary.BigEndian.Uint16(data[6:8]),
	}

	packet.UDPHeader = udpHeader
	return nil
}

// extractPayload extracts the payload from a packet
func (p *Parser) extractPayload(packet *Packet) {
	ipHeaderLen := int(packet.IPHeader.IHL) * 4
	var payloadStart int

	if packet.TCPHeader != nil {
		tcpHeaderLen := int(packet.TCPHeader.DataOffset) * 4
		payloadStart = 14 + ipHeaderLen + tcpHeaderLen
	} else if packet.UDPHeader != nil {
		payloadStart = 14 + ipHeaderLen + 8 // UDP header is 8 bytes
	} else {
		payloadStart = 14 + ipHeaderLen
	}

	if payloadStart < len(packet.RawData) {
		packet.Payload = packet.RawData[payloadStart:]
	}
}

// identifyPayloadType attempts to identify the type of payload
func (p *Parser) identifyPayloadType(payload []byte) PayloadType {
	if len(payload) == 0 {
		return PayloadUnknown
	}

	// Check for HTTP
	if bytes.HasPrefix(payload, []byte("GET ")) ||
		bytes.HasPrefix(payload, []byte("POST ")) ||
		bytes.HasPrefix(payload, []byte("HTTP/")) {
		return PayloadHTTP
	}

	// Check for JSON
	if payload[0] == '{' || payload[0] == '[' {
		return PayloadJSON
	}

	// Check for XML
	if len(payload) > 1 && payload[0] == '<' && payload[1] != '!' {
		return PayloadXML
	}

	// Check for DNS (simplified)
	if len(payload) >= 12 && payload[0] == 0 && payload[1] != 0 {
		// DNS messages typically start with a 0 byte for queries
		// This is still a very basic check
		return PayloadDNS
	}

	// Check for printable text
	isText := true
	for _, b := range payload {
		if b < 32 && b != 9 && b != 10 && b != 13 { // Allow tab, newline, carriage return
			isText = false
			break
		}
	}

	if isText {
		return PayloadText
	}

	return PayloadBinary
}
