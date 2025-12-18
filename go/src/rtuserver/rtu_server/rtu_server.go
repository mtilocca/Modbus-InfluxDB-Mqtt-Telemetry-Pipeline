package rtu_server

import (
	"encoding/binary"

	"math"
	"time"

	"rtuserver/logger"
	"rtuserver/types"

	"github.com/tarm/serial"
)

const slaveID byte = 1

func StartRTUServer(state *types.RTUState) {
	config := &serial.Config{
		Name:     "/dev/ttyRS485_A",
		Baud:     115200,
		Size:     8,
		Parity:   serial.ParityNone,
		StopBits: 1,
	}

	port, err := serial.OpenPort(config)
	if err != nil {
		logger.ErrorLogger.Fatalf("❌ Failed to open serial port: %v", err)
	}
	logger.DebugLogger.Println("✅ Modbus RTU Server running on /dev/ttyRS485_A")

	// Periodically update registers with random values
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
					val := randFloat32() * float32(scale)
					WriteFloat32ToRegisters(state, i, val)
					i++ // Skip next as it's part of float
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
		n, err := port.Read(buffer)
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
			HandleReadRegisters(state, req, port)
		case 0x06:
			HandleWriteSingleRegister(state, req, port)
		case 0x10:
			HandleWriteMultipleRegisters(state, req, port)
		default:
			logger.DebugLogger.Printf("⚠️ Unsupported function code: 0x%X", req[1])
		}
		state.Mutex.Unlock()
	}
}

func HandleReadRegisters(state *types.RTUState, req []byte, port *serial.Port) {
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

func HandleWriteSingleRegister(state *types.RTUState, req []byte, port *serial.Port) {
	if len(req) < 8 {
		logger.DebugLogger.Println("❌ Write request too short")
		return
	}
	addr := int(req[2])<<8 | int(req[3])
	val := int16(binary.BigEndian.Uint16(req[4:6]))

	if addr < 0 || addr >= len(*state.HoldingRegs) {
		logger.DebugLogger.Printf("❌ Write out of bounds: addr=%d", addr)
		return
	}

	if (*state.AddressTypeMap)[addr] == "float32" && addr+1 < len(*state.HoldingRegs) {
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

func HandleWriteMultipleRegisters(state *types.RTUState, req []byte, port *serial.Port) {
	startAddr := int(req[2])<<8 | int(req[3])
	quantity := int(req[4])<<8 | int(req[5])
	byteCount := int(req[6])

	if startAddr < 0 || startAddr+quantity > len(*state.HoldingRegs) || byteCount != quantity*2 {
		logger.DebugLogger.Println("❌ FC=0x10 validation failed")
		return
	}

	for i := 0; i < quantity; i++ {
		addr := startAddr + i
		val := int16(binary.BigEndian.Uint16(req[7+i*2 : 9+i*2]))
		if (*state.AddressTypeMap)[addr] == "float32" && addr+1 < len(*state.HoldingRegs) {
			if i+1 < quantity {
				high := uint32(binary.BigEndian.Uint16(req[7+i*2 : 9+i*2]))
				low := uint32(binary.BigEndian.Uint16(req[7+(i+1)*2 : 9+(i+1)*2]))
				bits := high<<16 | low
				value := math.Float32frombits(bits)
				WriteFloat32ToRegisters(state, addr, value)
				i++
				logger.DebugLogger.Printf("✏️ Float32 registers [%d,%d] written via FC=16", addr, addr+1)
				continue
			}
			logger.DebugLogger.Printf("⚠️ Incomplete float32 value at addr=%d", addr)
			continue
		}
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

func WriteFloat32ToRegisters(state *types.RTUState, start int, value float32) {
	bits := math.Float32bits(value)
	(*state.HoldingRegs)[start] = int16(bits >> 16)
	(*state.HoldingRegs)[start+1] = int16(bits & 0xFFFF)
}

func ModbusCRC(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if crc&1 != 0 {
				crc >>= 1
				crc ^= 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

func VerifyCRC(data []byte) bool {
	if len(data) < 3 {
		return false
	}
	crc := ModbusCRC(data[:len(data)-2])
	recv := binary.LittleEndian.Uint16(data[len(data)-2:])
	return crc == recv
}

func randFloat32() float32 {
	return float32(randFloat64())
}

func randFloat64() float64 {
	return float64(time.Now().UnixNano()%1000) / 10.0
}
