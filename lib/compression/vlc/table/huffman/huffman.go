package huffman

import (
	"errors"
	"fmt"
	"goarch/lib/compression/vlc/table"
	"strings"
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

type node struct {
	left      *node
	right     *node
	char      rune
	frequency int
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
		if v.Size == 0 {
			// Специальный случай: один символ
			res[k] = "0" // даем код "0" с размером 1
			continue
		}
		res[k] = strings.Repeat("0", v.Size-len(byteStr)) + byteStr
	}
	return res
}

func build(stat charStat) encodingTable {

	// 1. Создать список узлов из charStat (sкаждый символ = узел с частотой)
	nodes := make([]*node, 0, len(stat))
	for ch, quantity := range stat {
		nodes = append(nodes, &node{
			char:      ch,
			frequency: quantity,
		})
	}

	// 2. Пока в списке больше одного узла:
	for len(nodes) > 1 {
		//    a. Найти два узла с минимальными частотами
		min1, min2, err := findMins(nodes)
		if err != nil {
			return nil
		}
		//    b. Создать новый узел-родитель с частотой = сумма частот
		pnode := &node{
			left:      nodes[min1],
			right:     nodes[min2],
			frequency: nodes[min1].frequency + nodes[min2].frequency,
		}

		//    c. Удалить два найденных узла из списка
		if min1 < min2 {
			nodes = append(nodes[:min2], nodes[min2+1:]...)
			nodes = append(nodes[:min1], nodes[min1+1:]...)
		} else {
			nodes = append(nodes[:min1], nodes[min1+1:]...)
			nodes = append(nodes[:min2], nodes[min2+1:]...)
		}
		//    d. Добавить новый узел в список
		nodes = append(nodes, pnode)
	}
	// 3. Корень дерева = оставшийся узел
	// 4. Обойти дерево и присвоить коды каждому символу
	et := assignCodes(nodes[0])

	// 5. Вернуть encodingTable
	return et
}

func assignCodes(node *node) encodingTable {

	et := make(encodingTable)

	assignCode(node, 0, 0, et)
	return et
}

func assignCode(node *node, curr_code uint32, size_code int, et encodingTable) {
	if node.left == nil && node.right == nil {
		// лист
		if size_code == 0 {
			size_code = 1 // минимальный размер кода = 1 бит
		}
		et[node.char] = code{
			Char:     node.char,
			Quantity: node.frequency,
			Bits:     curr_code,
			Size:     size_code,
		}

	} else {
		if node.left != nil {
			var cc = curr_code << 1
			var sc = size_code + 1
			assignCode(node.left, cc, sc, et)
		}
		if node.right != nil {
			var cc = (curr_code << 1) | 1
			var sc = size_code + 1
			assignCode(node.right, cc, sc, et)
		}
	}
}

func findMins(nodes []*node) (min1 int, min2 int, err error) {

	if len(nodes) < 2 {
		return 0, 0, errors.New("findMins empty nodes")
	}

	// Инициализировать первыми двумя элементами
	tmin1Idx := 0
	tmin2Idx := 1
	tmin1f := nodes[0].frequency
	tmin2f := nodes[1].frequency

	// Убедиться, что min1 <= min2
	if tmin1f > tmin2f {
		tmin1Idx, tmin2Idx = tmin2Idx, tmin1Idx
		tmin1f, tmin2f = tmin2f, tmin1f
	}

	// Начать цикл с индекса 2
	for idx := 2; idx < len(nodes); idx++ {
		node := nodes[idx]
		// сравниваем
		if node.frequency < tmin1f {
			// Новый абсолютный минимум - старый min1 становится min2
			tmin2f = tmin1f
			tmin2Idx = tmin1Idx
			tmin1f = node.frequency
			tmin1Idx = idx
		} else if node.frequency < tmin2f {
			// Новый второй минимум
			tmin2f = node.frequency
			tmin2Idx = idx
		}
	}

	return tmin1Idx, tmin2Idx, nil
}

func newCharStat(text string) charStat {
	stat := make(charStat)
	for _, ch := range text {
		stat[ch]++
	}
	return stat
}
