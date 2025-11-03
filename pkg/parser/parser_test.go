package parser

import (
	"net"
	"testing"
)

func TestFlowIDString(t *testing.T) {
	flow := &FlowID{
		SrcIP:   net.ParseIP("192.168.1.1"),
		DstIP:   net.ParseIP("8.8.8.8"),
		SrcPort: 12345,
		DstPort: 443,
		Proto:   6,
	}

	expected := "192.168.1.1:12345->8.8.8.8:443 (6)"
	actual := flow.String()

	if actual != expected {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}

func TestIdentifyPayloadType(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name     string
		payload  []byte
		expected PayloadType
	}{
		{
			name:     "Empty payload",
			payload:  []byte{},
			expected: PayloadUnknown,
		},
		{
			name:     "JSON object",
			payload:  []byte(`{"key": "value"}`),
			expected: PayloadJSON,
		},
		{
			name:     "JSON array",
			payload:  []byte(`[1, 2, 3]`),
			expected: PayloadJSON,
		},
		{
			name:     "XML",
			payload:  []byte(`<root><item>value</item></root>`),
			expected: PayloadXML,
		},
		{
			name:     "HTTP GET",
			payload:  []byte("GET / HTTP/1.1\r\nHost: example.com\r\n\r\n"),
			expected: PayloadHTTP,
		},
		{
			name:     "HTTP POST",
			payload:  []byte("POST /api HTTP/1.1\r\nHost: example.com\r\n\r\n"),
			expected: PayloadHTTP,
		},
		{
			name:     "HTTP Response",
			payload:  []byte("HTTP/1.1 200 OK\r\nContent-Type: text/html\r\n\r\n<html>"),
			expected: PayloadHTTP,
		},
		{
			name:     "Plain text",
			payload:  []byte("This is plain text content"),
			expected: PayloadText,
		},
		{
			name:     "Binary data",
			payload:  []byte{0x00, 0x01, 0x02, 0x03, 0xFF},
			expected: PayloadBinary,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := parser.identifyPayloadType(test.payload)
			if actual != test.expected {
				t.Errorf("Expected %s, got %s", test.expected, actual)
			}
		})
	}
}
