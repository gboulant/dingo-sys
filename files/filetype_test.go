package files

import (
	"log"
	"path/filepath"
	"testing"
)

const TESTFILES_DIR = "testfiles"

func TestFileType(t *testing.T) {
	type testdata struct {
		fname string
		ftype FileType
	}

	var testdatas []testdata = []testdata{
		{"document.pdf", FTYPE_PDF},
		{"image.png", FTYPE_PNG},
		{"image.jpg", FTYPE_JPEG},
		{"image.gif", FTYPE_GIF},
	}

	for _, testdata := range testdatas {
		fname := testdata.fname
		fpath := filepath.Join(TESTFILES_DIR, fname)
		ftype, err := GetFileType(fpath)
		if err != nil {
			log.Printf("error on file %s (%s)", fname, err)
			continue
		}
		if ftype != testdata.ftype {
			log.Printf("error on file %s: type is %s (should be %s)", fname, ftype, testdata.ftype)
			continue
		}
		log.Printf("type of %-15s : %s", fname, ftype)
	}

}
