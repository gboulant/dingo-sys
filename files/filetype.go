package files

import (
	"errors"
	"fmt"
	"io"
	"os"
)

type FileType string

const (
	FTYPE_UNDEF FileType = "unknown"
	FTYPE_PDF   FileType = "PDF document"
	FTYPE_PNG   FileType = "PNG image data"
	FTYPE_GIF   FileType = "GIF image data"
	FTYPE_JPEG  FileType = "JPEG image data"
	FTYPE_OGG   FileType = "Ogg data"
	FTYPE_WAV   FileType = "WAV audio"
)

func (ft FileType) String() string {
	return string(ft)
}

func (ft FileType) Equals(other FileType) bool {
	return string(ft) == string(other)
}

const MAX_BYTES_TO_READ = 2 * 1024 // 2KB buffer to read file

// GetFileType returns the content type of the file, as the shell command file
// would return. The type is determined by analysing the header content of the
// file.
func GetFileType(fpath string) (ftype FileType, err error) {
	ftype = FTYPE_UNDEF

	// A complete implementation would check the nature of the file. In this
	// demo we juste check that it is a regular file and raise an error
	// if not
	finfo, err := os.Lstat(fpath)
	if err != nil {
		return ftype, err
	}
	if finfo.Mode()&os.ModeIrregular != 0 {
		return ftype, fmt.Errorf("file type not supported (%s)", err)
	}

	file, err := os.OpenFile(fpath, os.O_RDONLY, 0666)
	if err != nil {
		return ftype, err
	}
	defer file.Close()

	var header = make([]byte, MAX_BYTES_TO_READ)
	nbytes, err := file.Read(header)
	if err != nil && err != io.EOF {
		return ftype, err
	}
	header = header[:nbytes]
	lheader := len(header)

	if lheader != nbytes {
		return ftype, fmt.Errorf("header length is %d (should be %d)", lheader, nbytes)
	}

	return filetypeFromHeader(header)
}

func hasPrefix(bytes []byte, prefix string) bool {
	return len(bytes) >= len(prefix) && string(bytes[:len(prefix)]) == prefix
}

func filetypeFromHeader(header []byte) (ftype FileType, err error) {

	err = nil
	if hasPrefix(header, "%PDF") {
		ftype = FTYPE_PDF
	} else if hasPrefix(header, "\x89PNG\x0d\x0a\x1a\x0a") {
		ftype = FTYPE_PNG
	} else if hasPrefix(header, "GIF87a") || hasPrefix(header, "GIF89a") {
		ftype = FTYPE_GIF
	} else if hasPrefix(header, "\xff\xd8") {
		ftype = FTYPE_JPEG
	} else if hasPrefix(header, "OggS\x00\x02") {
		ftype = FTYPE_JPEG
	} else if hasPrefix(header, "RIF") && string(header[8:16]) == "WAVEfmt " {
		ftype = FTYPE_WAV
	} else {
		ftype = FTYPE_UNDEF
		err = errors.New("non supported file type")
	}

	return ftype, err
}
