package table

import "strings"

type decodingTree struct {
	Value string
	Zero  *decodingTree
	One   *decodingTree
}
type EncodingTable map[rune]string

type Generator interface {
	NewTable(text string) EncodingTable
}

func (et EncodingTable) BuildDecodingTree() decodingTree {
	res := decodingTree{}
	for ch, code := range et {
		res.add(code, ch)
	}
	return res
}

func (et *EncodingTable) Decode(str string) string {
	dt := et.BuildDecodingTree()

	return dt.Decode(str)

}

func (dt *decodingTree) Decode(code string) string {
	var buf strings.Builder
	currNode := dt
	for _, ch := range code {
		if currNode.Value != "" {
			buf.WriteString(currNode.Value)
			currNode = dt
		}
		switch ch {
		case '0':
			currNode = currNode.Zero
		case '1':
			currNode = currNode.One
		}
	}
	if currNode.Value != "" {
		buf.WriteString(currNode.Value)
	}
	return buf.String()
}
func (dt *decodingTree) add(code string, value rune) {
	currNode := dt
	for _, ch := range code {

		switch ch {
		case '0':
			if currNode.Zero == nil {
				currNode.Zero = &decodingTree{}
			}
			currNode = currNode.Zero
		case '1':
			if currNode.One == nil {
				currNode.One = &decodingTree{}
			}
			currNode = currNode.One
		}
	}
	currNode.Value = string(value)
}
