package cmd

import (
	"errors"
	"fmt"
	"goarch/lib/compression"
	"goarch/lib/compression/vlc"
	"goarch/lib/compression/vlc/table/huffman"
	shannonfanno "goarch/lib/compression/vlc/table/shannon_fanno"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var unpackCmd = &cobra.Command{
	Use:   "unpack",
	Short: "unpack the files",
	Run:   unpack,
}

func init() {
	rootCmd.AddCommand(unpackCmd)
	unpackCmd.Flags().StringP("method", "m", "huffman", "algorithm to use: vlc, huffman")

	if err := unpackCmd.MarkFlagRequired("method"); err != nil {
		handleError(err)
	}
}

const unpackedFileExtension = "txt"

var ErrNoFilesToUnpack = errors.New("no files to unpack")

func unpack(cmd *cobra.Command, args []string) {

	var decoder compression.Decoder

	if len(args) == 0 || args[0] == "" {
		handleError(ErrNoFilesToUnpack)
	}
	filePath := args[0]
	r, err := os.Open(filePath)
	if err != nil {
		handleError(err)
	}
	defer r.Close()

	data, err := io.ReadAll(r)
	if err != nil {
		handleError(err)
	}

	method := cmd.Flag("method").Value.String()
	switch method {
	case "vlc":
		decoder = vlc.New(shannonfanno.Generator{})
	case "huffman":
		decoder = vlc.New(huffman.Generator{})
	default:
		handleError(fmt.Errorf("unknown method: %s", method))
	}

	packed := decoder.Decode(data)
	// packed := "" + string(data) // TODO: Encode the data

	err = os.WriteFile(unpackedFileName(filePath), []byte(packed), 0644)
	if err != nil {
		handleError(err)
	}

}

func unpackedFileName(filePath string) string {
	fileName := filepath.Base(filePath)
	return strings.TrimSuffix(fileName, filepath.Ext(fileName)) + "." + unpackedFileExtension
}
