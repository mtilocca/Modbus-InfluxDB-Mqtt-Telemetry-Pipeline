// Package csvloader provides a shared CSV register-definition loader used by
// both modbusmqtt and rtuserver.  The expected CSV format is:
//
//	name, address, type, scale
//	sensor_temp, 100, float32, 0.1
//
// The header row is skipped.  Rows with fewer than 4 columns are ignored.
package csvloader

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"

	"modpipeline.local/pkg/types"
)

// LoadRegisters reads a register-definition CSV and returns the parsed slice.
// The Address column is parsed as a base-10 uint16; Type is trimmed of whitespace.
func LoadRegisters(path string) ([]types.RegisterDefinition, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error opening CSV %s: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.TrimLeadingSpace = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading CSV %s: %w", path, err)
	}

	var defs []types.RegisterDefinition
	for i, row := range rows {
		if i == 0 || len(row) < 4 {
			continue
		}
		addr, _ := strconv.ParseUint(strings.TrimSpace(row[1]), 10, 16)
		scale, _ := strconv.ParseFloat(strings.TrimSpace(row[3]), 64)
		defs = append(defs, types.RegisterDefinition{
			Name:    strings.TrimSpace(row[0]),
			Address: uint16(addr),
			Type:    strings.TrimSpace(row[2]),
			Scale:   scale,
		})
	}
	return defs, nil
}
