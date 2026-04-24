package wisp

import (
	"bytes"
	"encoding/binary"

	"github.com/gorilla/websocket"
)

// wisp mumbo jumbo

const (
	PACKET_CONNECT  = 0x01
	PACKET_DATA     = 0x02
	PACKET_CONTINUE = 0x03
	PACKET_CLOSE    = 0x04

	FIELD_TCP = 0x01
	FIELD_UDP = 0x02
)

func WispSendConnect(ws *websocket.Conn, sid uint32, sType byte, hostname string, port uint16) error {
	var buf bytes.Buffer
	buf.WriteByte(PACKET_CONNECT)
	binary.Write(&buf, binary.LittleEndian, sid)
	buf.WriteByte(sType)
	binary.Write(&buf, binary.LittleEndian, port)
	buf.WriteString(hostname)
	return ws.WriteMessage(websocket.BinaryMessage, buf.Bytes())
}

// sendData sends a DATA packet for streamID and updates flow control
func WispSendData(ws *websocket.Conn, sid uint32, data []byte) error {
	var buf bytes.Buffer
	buf.WriteByte(PACKET_DATA)
	binary.Write(&buf, binary.LittleEndian, sid)
	buf.Write(data)
	return ws.WriteMessage(websocket.BinaryMessage, buf.Bytes())
}

func WispSendClose(ws *websocket.Conn, sid uint32, reason byte) error {
	var buf bytes.Buffer
	buf.WriteByte(PACKET_CLOSE)
	binary.Write(&buf, binary.LittleEndian, sid)
	buf.WriteByte(reason)
	return ws.WriteMessage(websocket.BinaryMessage, buf.Bytes())
}
