package core

import (
	"os"
	"strings"
)

type File struct {
	Path  string
	Raw   []byte
	Data  string
	Lines []string
}

func NewFile(path string) *File {
	f := File{Path: path}
	return &f
}

func (f *File) ReadAll() error {
	// not implemented
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return err
	}
	f.Raw = data
	f.Data = string(data)

	spl := strings.Split(f.Data, "\n")
	f.Lines = spl[:len(spl)-1]
	return nil
}
