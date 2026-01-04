package vlc

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"goarch/lib/compression/vlc/table"
	"log"
	"strings"
	"unicode"
)

type EncoderDecoder struct {
	tblGenerator table.Generator
}

func New(tblGenerator table.Generator) EncoderDecoder {
	return EncoderDecoder{tblGenerator: tblGenerator}
}

func (ed EncoderDecoder) Decode(encodedData []byte) string {
	tbl, data := parseFile(encodedData)
	return tbl.Decode(data)
}

func parseFile(data []byte) (table.EncodingTable, string) {
	const (
		tableSizeBytesCount = 4
		dataSizeBytesCount  = 4
	)
	tableSizeBinary, data := data[:tableSizeBytesCount], data[tableSizeBytesCount:]
	dataSizeBinary, data := data[:dataSizeBytesCount], data[dataSizeBytesCount:]

	tableSize := binary.BigEndian.Uint32(tableSizeBinary)
	dataSize := binary.BigEndian.Uint32(dataSizeBinary)
	tblBinary, data := data[:tableSize], data[tableSize:]

	tbl, err := decodeTable(tblBinary)
	if err != nil {
		log.Fatal("fuck up decodeTable")
	}
	body := NewBinChunks(data).Join()

	return tbl, body[:dataSize]

}
func (ed EncoderDecoder) Encode(str string) []byte {
	// перевести строку в hex chunks
	tbl := ed.tblGenerator.NewTable(str)
	encoded := encodeBit(str, tbl)
	// перевести строку в binary string
	return buildEncodedFile(tbl, encoded)
}

func buildEncodedFile(tbl table.EncodingTable, data string) []byte {
	encodeTbl := encodeTable(tbl)
	var buf bytes.Buffer
	//
	buf.Write(encodeInt(len(encodeTbl)))
	buf.Write(encodeInt(len(data)))
	buf.Write(encodeTbl)
	buf.Write(splitByChunks(data, chunkSize).Bytes())
	return buf.Bytes()
}
func encodeInt(num int) []byte {
	res := make([]byte, 4)
	binary.BigEndian.PutUint32(res, uint32(num))
	return res
}
func decodeTable(tblBinary []byte) (table.EncodingTable, error) {
	var tbl table.EncodingTable

	r := bytes.NewReader(tblBinary)
	if err := gob.NewDecoder(r).Decode(&tbl); err != nil {
		return nil, err
	}
	return tbl, nil
}
func encodeTable(tbl table.EncodingTable) []byte {
	var tableBuf bytes.Buffer
	if err := gob.NewEncoder(&tableBuf).Encode(tbl); err != nil {
		// panic(err)
		log.Fatal(err)
	}
	return tableBuf.Bytes()
}

// exportText убирает ! перед каждым символом
func exportText(text string) string {
	var buf strings.Builder
	isCapital := false
	for _, char := range text {
		if char == '!' {
			isCapital = true
			continue
		}
		if isCapital {
			buf.WriteRune(unicode.ToUpper(char))
			isCapital = false
			continue
		}
		buf.WriteRune(char)
	}
	return buf.String()
}

// encodeBit encodes the string to binary
// returns the string of binary bits
func encodeBit(str string, table table.EncodingTable) string {
	// TODO: Encode the string to binary
	var buf strings.Builder
	for _, char := range str {
		buf.WriteString(bin(char, table))
	}
	return buf.String()
}

func bin(ch rune, table table.EncodingTable) string {
	bin, ok := table[ch]
	if !ok {
		panic("unknown character: " + string(ch))
	}
	return bin
}
