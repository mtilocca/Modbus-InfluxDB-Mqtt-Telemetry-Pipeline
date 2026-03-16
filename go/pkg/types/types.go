package types

import "sync"

// RegisterDefinition describes a single Modbus register or register pair.
// Address is the Modbus holding-register address (0-based).
// For rtuserver the address is assigned sequentially by the CSV loader.
type RegisterDefinition struct {
	Name    string
	Address uint16
	Type    string  // "int16", "uint16", "float32"
	Scale   float64
}

// DecodedValue holds a decoded and scaled register reading from modbusmqtt.
type DecodedValue struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// MQTTValue is the JSON payload exchanged over MQTT between modbusmqtt and rtuserver.
type MQTTValue struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// RTUState is the shared in-memory register store for the Modbus RTU server.
type RTUState struct {
	HoldingRegs      *[]int16
	ScalingFactors   *map[int]float64
	NameToAddressMap *map[string]int
	AddressTypeMap   *map[int]string
	Mutex            *sync.Mutex
}

// NewRTUState creates an initialised RTUState ready for register loading.
func NewRTUState(size int) *RTUState {
	regs := make([]int16, size)
	scales := make(map[int]float64)
	names := make(map[string]int)
	addrTypes := make(map[int]string)
	return &RTUState{
		HoldingRegs:      &regs,
		ScalingFactors:   &scales,
		NameToAddressMap: &names,
		AddressTypeMap:   &addrTypes,
		Mutex:            &sync.Mutex{},
	}
}
