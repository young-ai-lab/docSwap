package word

import (
	"fmt"
	"io"
	"os"
)

// FileSource 文件路径源
type FileSource struct {
	path string
}

// NewFileSource 创建文件源
func NewFileSource(path string) *FileSource {
	return &FileSource{path: path}
}

// Reader 返回文件读取器
func (fs *FileSource) Reader() (io.ReadCloser, error) {
	file, err := os.Open(fs.path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return file, nil
}

// Close 关闭文件源
func (fs *FileSource) Close() error {
	return nil
}
