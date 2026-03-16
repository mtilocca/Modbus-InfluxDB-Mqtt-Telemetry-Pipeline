// Package data loads register definitions from CSV into the shared RTUState.
package data

import (
	"modpipeline.local/pkg/csvloader"
	"modpipeline.local/pkg/logger"
	"modpipeline.local/pkg/types"
)

// LoadRegisterDefinition populates state from the CSV at csvPath.
// It uses the shared csvloader and assigns sequential register addresses
// based on row order, with float32 registers occupying two slots.
func LoadRegisterDefinition(csvPath string, state *types.RTUState) error {
	defs, err := csvloader.LoadRegisters(csvPath)
	if err != nil {
		return err
	}

	var offset int
	for _, def := range defs {
		(*state.NameToAddressMap)[def.Name] = offset
		(*state.AddressTypeMap)[offset] = def.Type

		if def.Type == "float32" {
			*state.HoldingRegs = append(*state.HoldingRegs, 0, 0)
			(*state.ScalingFactors)[offset] = def.Scale
			(*state.AddressTypeMap)[offset+1] = def.Type
			offset += 2
		} else {
			*state.HoldingRegs = append(*state.HoldingRegs, 0)
			if def.Scale != 1.0 {
				(*state.ScalingFactors)[offset] = def.Scale
			}
			offset++
		}
	}

	logger.DebugLogger.Printf("📦 Loaded %d Modbus registers from %s", offset, csvPath)
	return nil
}
