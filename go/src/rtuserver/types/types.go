package types

import "sync"

type RegisterDefinition struct {
	Name  string
	Type  string
	Scale float64
}

type MQTTValue struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

type RTUState struct {
	HoldingRegs      *[]int16
	ScalingFactors   *map[int]float64
	NameToAddressMap *map[string]int
	AddressTypeMap   *map[int]string
	Mutex            *sync.Mutex
}

// Factory function to create shared state
func NewRTUState(size int) *RTUState {
	regs := make([]int16, size)
	scales := make(map[int]float64)
	names := make(map[string]int)
	types := make(map[int]string)
	return &RTUState{
		HoldingRegs:      &regs,
		ScalingFactors:   &scales,
		NameToAddressMap: &names,
		AddressTypeMap:   &types,
		Mutex:            &sync.Mutex{},
	}
}
