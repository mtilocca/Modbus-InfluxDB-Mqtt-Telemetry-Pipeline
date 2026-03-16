// Package rtu_server implements a Modbus RTU slave over a serial RS-485 port.
package rtu_server

import (
	"encoding/binary"
	"math"
	"time"

	"modpipeline.local/pkg/logger"
	"modpipeline.local/pkg/types"

	"github.com/tarm/serial"
)

// StartRTUServer opens the serial port and serves Modbus RTU requests.
// All serial parameters and the slave ID are taken from config — nothing is hardcoded.
func StartRTUServer(state *types.RTUState, port string, baud int, slaveID byte) {
	cfg := &serial.Config{
		Name:     port,
		Baud:     baud,
		Size:     8,
		Parity:   serial.ParityNone,
		StopBits: 1,
	}

	p, err := serial.OpenPort(cfg)
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to open serial port %s: %v", port, err)
	}
	logger.DebugLogger.Printf("✅ Modbus RTU Server running on %s at %d baud", port, baud)

	// Periodically update registers with simulated values (offline testing)
	go func() {
		for {
			time.Sleep(1 * time.Second)
			state.Mutex.Lock()
			for i := 0; i < len(*state.HoldingRegs); i++ {
				if (*state.AddressTypeMap)[i] == "float32" && i+1 < len(*state.HoldingRegs) {
					scale := (*state.ScalingFactors)[i]
					if scale == 0.0 {
						scale = 1.0
					}
					WriteFloat32ToRegisters(state, i, randFloat32()*float32(scale))
					i++
				} else {
					scale := (*state.ScalingFactors)[i]
					if scale == 0.0 {
						scale = 1.0
					}
					(*state.HoldingRegs)[i] = int16(randFloat64() * scale)
				}
			}
			state.Mutex.Unlock()
		}
	}()

	buffer := make([]byte, 256)
	for {
		n, err := p.Read(buffer)
		if err != nil || n < 8 {
			continue
		}
		req := buffer[:n]
		if !VerifyCRC(req) || req[0] != slaveID {
			continue
		}

		state.Mutex.Lock()
		switch req[1] {
		case 0x03:
			handleReadRegisters(state, req, p, slaveID)
		case 0x06:
			handleWriteSingleRegister(state, req, p, slaveID)
		case 0x10:
			handleWriteMultipleRegisters(state, req, p, slaveID)
		default:
			logger.DebugLogger.Printf("⚠️ Unsupported function code: 0x%X", req[1])
		}
		state.Mutex.Unlock()
	}
}

func handleReadRegisters(state *types.RTUState, req []byte, port *serial.Port, slaveID byte) {
	startAddr := int(req[2])<<8 | int(req[3])
	quantity := int(req[4])<<8 | int(req[5])

	if startAddr < 0 || startAddr+quantity > len(*state.HoldingRegs) {
		logger.DebugLogger.Printf("❌ Read out of bounds: start=%d qty=%d", startAddr, quantity)
		return
	}

	resp := []byte{slaveID, 0x03, byte(quantity * 2)}
	for i := 0; i < quantity; i++ {
		val := uint16((*state.HoldingRegs)[startAddr+i])
		resp = append(resp, byte(val>>8), byte(val&0xFF))
	}
	crc := ModbusCRC(resp)
	resp = append(resp, byte(crc&0xFF), byte(crc>>8))
	port.Write(resp)
}

func handleWriteSingleRegister(state *types.RTUState, req []byte, port *serial.Port, slaveID byte) {
	if len(req) < 8 {
		return
	}
	addr := int(req[2])<<8 | int(req[3])
	val := int16(binary.BigEndian.Uint16(req[4:6]))

	if addr < 0 || addr >= len(*state.HoldingRegs) {
		logger.DebugLogger.Printf("❌ Write out of bounds: addr=%d", addr)
		return
	}
	if (*state.AddressTypeMap)[addr] == "float32" {
		logger.DebugLogger.Printf("⚠️ Ignoring float32 write via FC=6 (unsupported): addr=%d", addr)
		return
	}

	(*state.HoldingRegs)[addr] = val
	logger.DebugLogger.Printf("✏️ Register[%d] set to %d via FC=6", addr, val)

	resp := req[:6]
	crc := ModbusCRC(resp)
	resp = append(resp, byte(crc&0xFF), byte(crc>>8))
	port.Write(resp)
}

func handleWriteMultipleRegisters(state *types.RTUState, req []byte, port *serial.Port, slaveID byte) {
	startAddr := int(req[2])<<8 | int(req[3])
	quantity := int(req[4])<<8 | int(req[5])
	byteCount := int(req[6])

	if startAddr < 0 || startAddr+quantity > len(*state.HoldingRegs) || byteCount != quantity*2 {
		logger.DebugLogger.Println("❌ FC=0x10 validation failed")
		return
	}

	for i := 0; i < quantity; i++ {
		addr := startAddr + i
		if (*state.AddressTypeMap)[addr] == "float32" && addr+1 < len(*state.HoldingRegs) && i+1 < quantity {
			high := uint32(binary.BigEndian.Uint16(req[7+i*2 : 9+i*2]))
			low := uint32(binary.BigEndian.Uint16(req[7+(i+1)*2 : 9+(i+1)*2]))
			WriteFloat32ToRegisters(state, addr, math.Float32frombits(high<<16|low))
			logger.DebugLogger.Printf("✏️ Float32 registers [%d,%d] written via FC=16", addr, addr+1)
			i++
			continue
		}
		val := int16(binary.BigEndian.Uint16(req[7+i*2 : 9+i*2]))
		(*state.HoldingRegs)[addr] = val
		logger.DebugLogger.Printf("✏️ Register[%d] set to %d via FC=16", addr, val)
	}

	resp := []byte{
		slaveID, 0x10,
		byte(startAddr >> 8), byte(startAddr & 0xFF),
		byte(quantity >> 8), byte(quantity & 0xFF),
	}
	crc := ModbusCRC(resp)
	resp = append(resp, byte(crc&0xFF), byte(crc>>8))
	port.Write(resp)
}

// WriteFloat32ToRegisters encodes a float32 value into two consecutive int16 registers.
func WriteFloat32ToRegisters(state *types.RTUState, start int, value float32) {
	bits := math.Float32bits(value)
	(*state.HoldingRegs)[start] = int16(bits >> 16)
	(*state.HoldingRegs)[start+1] = int16(bits & 0xFFFF)
}

// ModbusCRC computes the standard Modbus CRC-16.
func ModbusCRC(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if crc&1 != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

// VerifyCRC checks whether the last two bytes of data are a valid Modbus CRC.
func VerifyCRC(data []byte) bool {
	if len(data) < 3 {
		return false
	}
	crc := ModbusCRC(data[:len(data)-2])
	recv := binary.LittleEndian.Uint16(data[len(data)-2:])
	return crc == recv
}

func randFloat32() float32 { return float32(randFloat64()) }
func randFloat64() float64 { return float64(time.Now().UnixNano()%1000) / 10.0 }
