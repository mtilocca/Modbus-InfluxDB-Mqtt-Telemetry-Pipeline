package data

import (
	"encoding/csv"
	"os"
	"rtuserver/logger"
	"strconv"
	"strings"

	"rtuserver/types"
)

func LoadRegisterDefinition(csvPath string, state *types.RTUState) error {
	file, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	var offset int
	for i, row := range records {
		if i == 0 {
			continue // Skip header
		}

		name := strings.TrimSpace(row[0])
		typ := strings.TrimSpace(row[2])
		scale, _ := strconv.ParseFloat(row[3], 64)

		(*state.NameToAddressMap)[name] = offset
		(*state.AddressTypeMap)[offset] = typ

		if typ == "float32" {
			*state.HoldingRegs = append(*state.HoldingRegs, 0, 0)
			(*state.ScalingFactors)[offset] = scale
			(*state.AddressTypeMap)[offset+1] = typ
			offset += 2
		} else {
			*state.HoldingRegs = append(*state.HoldingRegs, 0)
			if scale != 1.0 {
				(*state.ScalingFactors)[offset] = scale
			}
			offset++
		}
	}

	logger.DebugLogger.Printf("📦 Loaded %d Modbus registers from CSV", offset)
	return nil
}
