package convert

import (
	"math/big"
	"net/netip"
)

type standardTypes struct {
	Address netip.Addr
	Pointer *netip.Addr
	Total   *big.Int
}

type bigByValue struct {
	Total big.Int
}

func knownRows() []row {
	address := netip.MustParseAddr("10.0.0.1")
	precision := []string{"field Total of standardTypes is a number but big.Int can lose precision above 2^53"}

	return []row{
		{name: "netip address and big int", value: standardTypes{Address: address, Pointer: &address, Total: big.NewInt(5)}, warnings: precision},
		{name: "zero netip address and nil big int", value: standardTypes{}, warnings: precision},
		{name: "big int by value is not marshaled as a number", value: bigByValue{}, warnings: []string{"field Total of bigByValue is unknown"}},
	}
}
