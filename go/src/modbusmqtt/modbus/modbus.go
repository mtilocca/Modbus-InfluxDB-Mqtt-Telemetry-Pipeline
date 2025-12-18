// modbus.go
package modbus

import (
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	logger "modbusmqtt/logger"
	"modbusmqtt/types"

	modbuslib "github.com/goburrow/modbus"
)

// LoadCSV reads register definitions from a CSV file.
func LoadCSV(path string) ([]types.RegisterDefinition, error) {
	logger.DebugLogger.Printf("⌛ Loading CSV file from path: %s", path)
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening CSV %s: %v", path, err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading CSV %s: %v", path, err)
	}

	var defs []types.RegisterDefinition
	for i, r := range rows {
		if i == 0 || len(r) < 4 {
			continue
		}
		addr, _ := strconv.Atoi(r[1])
		scale, _ := strconv.ParseFloat(r[3], 64)
		defs = append(defs, types.RegisterDefinition{
			Name:    r[0],
			Address: uint16(addr),
			Type:    r[2],
			Scale:   scale,
		})
	}
	logger.DebugLogger.Printf("✅ Loaded %d register definitions", len(defs))
	return defs, nil
}

// DecodeRegisters reads only the necessary blocks (max 125 registers per read),
// combining float32 words correctly and scaling int16/uint16.
func DecodeRegisters(client modbuslib.Client, defs []types.RegisterDefinition, mu *sync.Mutex) ([]types.DecodedValue, error) {
	if len(defs) == 0 {
		return nil, nil
	}

	// sort by address
	sort.Slice(defs, func(i, j int) bool { return defs[i].Address < defs[j].Address })

	// helper: how many registers each type uses
	words := func(t string) uint16 {
		if t == "float32" {
			return 2
		}
		return 1
	}

	// build contiguous read blocks up to 125 regs
	type blk struct {
		start, end uint16
		defs       []types.RegisterDefinition
	}
	var blocks []blk
	for i := 0; i < len(defs); {
		start := defs[i].Address
		end := start + words(defs[i].Type) - 1
		j := i + 1
		for j < len(defs) {
			next := defs[j].Address
			nextEnd := next + words(defs[j].Type) - 1
			if nextEnd-start >= 125 {
				break
			}
			if nextEnd > end {
				end = nextEnd
			}
			j++
		}
		blocks = append(blocks, blk{start, end, defs[i:j]})
		i = j
	}

	// allocate full read buffer
	minAddr := defs[0].Address
	maxAddr := defs[len(defs)-1].Address + words(defs[len(defs)-1].Type) - 1
	fullLen := int(maxAddr-minAddr+1) * 2
	allBytes := make([]byte, fullLen)

	// read each block under lock
	for _, b := range blocks {
		count := b.end - b.start + 1
		logger.DebugLogger.Printf("📚 Reading %d regs from %d to %d", count, b.start, b.end)
		t0 := time.Now()
		mu.Lock()
		data, err := client.ReadHoldingRegisters(b.start, count)
		mu.Unlock()
		if err != nil {
			return nil, fmt.Errorf("read error %d→%d: %v", b.start, b.end, err)
		}
		logger.DebugLogger.Printf("⏱ Read took %s", time.Since(t0))
		copy(allBytes[(b.start-minAddr)*2:], data)
	}

	// decode each definition
	var out []types.DecodedValue
	t1 := time.Now()
	for _, def := range defs {
		off := int(def.Address-minAddr) * 2
		switch def.Type {
		case "float32":
			// need 4 bytes
			if off+4 > len(allBytes) {
				logger.ErrorLogger.Printf("❌ Skipping %s: insufficient bytes for float32", def.Name)
				continue
			}
			hi := binary.BigEndian.Uint16(allBytes[off : off+2])
			lo := binary.BigEndian.Uint16(allBytes[off+2 : off+4])
			bits := uint32(hi)<<16 | uint32(lo)
			val := float64(math.Float32frombits(bits)) * def.Scale
			out = append(out, types.DecodedValue{Name: def.Name, Value: val})

		case "int16":
			if off+2 > len(allBytes) {
				logger.ErrorLogger.Printf("❌ Skipping %s: insufficient bytes for int16", def.Name)
				continue
			}
			raw := int16(binary.BigEndian.Uint16(allBytes[off : off+2]))
			val := float64(raw) / def.Scale
			out = append(out, types.DecodedValue{Name: def.Name, Value: val})

		case "uint16":
			if off+2 > len(allBytes) {
				logger.ErrorLogger.Printf("❌ Skipping %s: insufficient bytes for uint16", def.Name)
				continue
			}
			raw := binary.BigEndian.Uint16(allBytes[off : off+2])
			val := float64(raw) / def.Scale
			out = append(out, types.DecodedValue{Name: def.Name, Value: val})

		default:
			logger.ErrorLogger.Printf("❌ Unknown type %s for %s", def.Type, def.Name)
		}
	}
	logger.DebugLogger.Printf("⏱ Decoded %d regs in %s", len(defs), time.Since(t1))
	return out, nil
}
