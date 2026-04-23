package exporter

import (
	"encoding/json"
	"os"

	"github.com/dhanifu/goserok/pkg/model"
)

func ToJSON(filename string, data []model.Product) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}
