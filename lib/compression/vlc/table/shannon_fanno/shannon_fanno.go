package shannonfanno

import (
	"fmt"
	"goarch/lib/compression/vlc/table"
	"math"
	"sort"
	"strings"

	"github.com/k0kubun/pp/v3"
)

type Generator struct {
}

type charStat map[rune]int

type encodingTable map[rune]code

type code struct {
	Char     rune
	Quantity int
	Bits     uint32
	Size     int
}

func NewGenerator() Generator {
	return Generator{}
}
func (g Generator) NewTable(text string) table.EncodingTable {
	return build(newCharStat(text)).Export()
}

func (et encodingTable) Export() map[rune]string {
	res := make(map[rune]string)
	for k, v := range et {
		byteStr := fmt.Sprintf("%b", v.Bits)
		res[k] = strings.Repeat("0", v.Size-len(byteStr)) + byteStr
	}
	return res
}

func build(stat charStat) encodingTable {
	codes := make([]code, 0, len(stat))
	for ch, quantity := range stat {
		codes = append(codes, code{
			Char:     ch,
			Quantity: quantity,
		})
	}
	sort.Slice(codes, func(i, j int) bool {
		if codes[i].Quantity != codes[j].Quantity {
			return codes[i].Quantity > codes[j].Quantity
		}
		return codes[i].Char < codes[j].Char
	})
	assignCodes(codes)

	res := make(encodingTable)
	for _, code := range codes {
		res[code.Char] = code
	}
	return res
}
func assignCodes(codes []code) {
	if len(codes) < 2 {
		return
	}
	devidePosition := bestDevidePosition(codes)

	for i := 0; i < len(codes); i++ {
		codes[i].Bits <<= 1
		codes[i].Size++
		if i >= devidePosition {
			codes[i].Bits |= 1
		}
	}
	assignCodes(codes[:devidePosition])
	assignCodes(codes[devidePosition:])

}

func bestDevidePosition(codes []code) int {
	left := 0
	total := 0
	var prevDiff int = math.MaxInt
	bestPos := 0
	for _, code := range codes {
		total += code.Quantity
	}
	pp.Println(total)
	for i := 0; i < len(codes)-1; i++ {
		left += codes[i].Quantity
		right := total - left
		diff := int(math.Abs(float64(right - left)))
		if diff >= prevDiff {
			break
		}
		prevDiff = diff
		bestPos = i + 1
	}
	return bestPos
}
func newCharStat(text string) charStat {
	stat := make(charStat)
	for _, ch := range text {
		stat[ch]++
	}
	return stat
}
