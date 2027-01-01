package bililive

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/andybalholm/brotli"
)

const (
	packetHeaderLen = 16

	protoPlain  uint16 = 0
	protoInt    uint16 = 1
	protoZlib   uint16 = 2
	protoBrotli uint16 = 3

	opHeartbeat      uint32 = 2
	opHeartbeatReply uint32 = 3
	opMessage        uint32 = 5
	opAuth           uint32 = 7
	opAuthReply      uint32 = 8

	maxDecompressedBytes = 4 << 20 // 4 MiB safety cap against malformed/zip-bomb packets
	maxDecodeDepth       = 4
)

// Danmaku represents one parsed DANMU_MSG event from a Bilibili live room.
type Danmaku struct {
	UID      int64
	UserName string
	Text     string
	IsAdmin  bool
}

type decodedPacket struct {
	ProtoVer uint16
	Op       uint32
	Body     []byte
}

// encodePacket packs one Bilibili Live WebSocket frame (16-byte big-endian header + body).
func encodePacket(protoVer uint16, op uint32, body []byte) []byte {
	totalLen := uint32(packetHeaderLen + len(body))
	buf := make([]byte, totalLen)
	binary.BigEndian.PutUint32(buf[0:4], totalLen)
	binary.BigEndian.PutUint16(buf[4:6], packetHeaderLen)
	binary.BigEndian.PutUint16(buf[6:8], protoVer)
	binary.BigEndian.PutUint32(buf[8:12], op)
	binary.BigEndian.PutUint32(buf[12:16], 1)
	copy(buf[packetHeaderLen:], body)
	return buf
}

// decodePackets parses one or more concatenated/compressed Bilibili Live WebSocket frames.
func decodePackets(raw []byte) ([]decodedPacket, error) {
	return decodePacketsDepth(raw, 0)
}

func decodePacketsDepth(raw []byte, depth int) ([]decodedPacket, error) {
	if depth > maxDecodeDepth {
		return nil, errors.New("bilibili live frame nesting too deep")
	}
	var out []decodedPacket
	offset := 0
	for offset+packetHeaderLen <= len(raw) {
		packetLen := int(binary.BigEndian.Uint32(raw[offset : offset+4]))
		headerLen := int(binary.BigEndian.Uint16(raw[offset+4 : offset+6]))
		protoVer := binary.BigEndian.Uint16(raw[offset+6 : offset+8])
		op := binary.BigEndian.Uint32(raw[offset+8 : offset+12])
		if packetLen < headerLen || headerLen < packetHeaderLen || offset+packetLen > len(raw) {
			return out, fmt.Errorf("invalid bilibili live frame header: len=%d header=%d remaining=%d", packetLen, headerLen, len(raw)-offset)
		}
		body := raw[offset+headerLen : offset+packetLen]
		offset += packetLen

		if op == opMessage && (protoVer == protoZlib || protoVer == protoBrotli) {
			unpacked, err := decompressPayload(protoVer, body)
			if err != nil {
				return out, err
			}
			nested, err := decodePacketsDepth(unpacked, depth+1)
			if err != nil {
				return out, err
			}
			out = append(out, nested...)
			continue
		}

		copied := make([]byte, len(body))
		copy(copied, body)
		out = append(out, decodedPacket{ProtoVer: protoVer, Op: op, Body: copied})
	}
	return out, nil
}

func decompressPayload(protoVer uint16, body []byte) ([]byte, error) {
	var reader io.Reader
	switch protoVer {
	case protoZlib:
		zr, err := zlib.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("open zlib reader: %w", err)
		}
		defer zr.Close()
		reader = zr
	case protoBrotli:
		reader = brotli.NewReader(bytes.NewReader(body))
	default:
		return body, nil
	}
	limited := io.LimitReader(reader, maxDecompressedBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("decompress bilibili live payload: %w", err)
	}
	if len(data) > maxDecompressedBytes {
		return nil, errors.New("bilibili live payload exceeded safety limit")
	}
	return data, nil
}

// parseDanmaku extracts a DANMU_MSG event from a JSON message body.
// Non-danmaku commands (gifts, room stats, etc.) return (Danmaku{}, false).
func parseDanmaku(payload []byte) (Danmaku, bool) {
	var envelope struct {
		Cmd  string            `json:"cmd"`
		Info []json.RawMessage `json:"info"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return Danmaku{}, false
	}
	if envelope.Cmd != "DANMU_MSG" && !strings.HasPrefix(envelope.Cmd, "DANMU_MSG:") {
		return Danmaku{}, false
	}
	if len(envelope.Info) < 3 {
		return Danmaku{}, false
	}
	var text string
	if err := json.Unmarshal(envelope.Info[1], &text); err != nil {
		return Danmaku{}, false
	}
	var userMeta []json.RawMessage
	if err := json.Unmarshal(envelope.Info[2], &userMeta); err != nil || len(userMeta) < 2 {
		return Danmaku{}, false
	}
	uid := parseJSONInt64(userMeta[0])
	var userName string
	_ = json.Unmarshal(userMeta[1], &userName)
	var isAdmin bool
	if len(userMeta) >= 3 {
		isAdmin = parseJSONInt64(userMeta[2]) == 1
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return Danmaku{}, false
	}
	return Danmaku{
		UID:      uid,
		UserName: strings.TrimSpace(userName),
		Text:     text,
		IsAdmin:  isAdmin,
	}, true
}

func parseJSONInt64(raw json.RawMessage) int64 {
	var n int64
	if err := json.Unmarshal(raw, &n); err == nil {
		return n
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return int64(f)
	}
	return 0
}
