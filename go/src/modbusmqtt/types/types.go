package types

import (
	"encoding/binary"
	"math"
)

type RegisterDefinition struct {
	Name    string
	Address uint16
	Type    string
	Scale   float64
}

type DecodedValue struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

func DecodeRegisters(defs []RegisterDefinition, data []byte, startAddress uint16) []map[string]interface{} {
	var result []map[string]interface{}

	for _, def := range defs {
		offset := (def.Address - startAddress) * 2
		if int(offset)+2 > len(data) {
			continue // skip if data out of bounds
		}

		var value float64
		switch def.Type {
		case "int16":
			value = float64(int16(binary.BigEndian.Uint16(data[offset:])))
		case "uint16":
			value = float64(binary.BigEndian.Uint16(data[offset:]))
		case "float32":
			if int(offset)+4 > len(data) {
				continue
			}
			bits := binary.BigEndian.Uint32(data[offset:])
			value = float64(math.Float32frombits(bits))
		default:
			continue
		}
		value *= def.Scale

		result = append(result, map[string]interface{}{
			"name":  def.Name,
			"value": value,
		})
	}

	return result
}
