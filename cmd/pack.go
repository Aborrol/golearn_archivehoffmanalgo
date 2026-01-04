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

var packCmd = &cobra.Command{
	Use:   "pack",
	Short: "pack the files",
	Run:   pack,
}

func init() {
	rootCmd.AddCommand(packCmd)
	packCmd.Flags().StringP("method", "m", "huffman", "algorithm to use: vlc")

	if err := packCmd.MarkFlagRequired("method"); err != nil {
		handleError(err)
	}
}

const packedFileExtension = "vlc"

var ErrNoFilesToPack = errors.New("no files to pack")

func pack(cmd *cobra.Command, args []string) {
	var encoder compression.Encoder
	if len(args) == 0 || args[0] == "" {
		handleError(ErrNoFilesToPack)
	}
	filePath := args[0]
	r, err := os.Open(filePath)
	if err != nil {
		handleError(err)
	}
	defer r.Close()

	method := cmd.Flag("method").Value.String()
	switch method {
	case "vlc":
		encoder = vlc.New(shannonfanno.Generator{})
	case "huffman":
		encoder = vlc.New(huffman.Generator{})
	default:
		handleError(fmt.Errorf("unknown method: %s", method))
	}

	data, err := io.ReadAll(r)
	if err != nil {
		handleError(err)
	}

	packed := encoder.Encode(string(data))
	err = os.WriteFile(packedFileName(filePath), packed, 0644)
	if err != nil {
		handleError(err)
	}

}

func packedFileName(filePath string) string {
	fileName := filepath.Base(filePath)
	return strings.TrimSuffix(fileName, filepath.Ext(fileName)) + "." + packedFileExtension
}
