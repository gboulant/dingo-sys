package shell

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Unzip decompress a zip archive, moving all files and folders
// within the zip file to the specifid directory (dirpath).
func Unzip(zippath string, dirpath string) (fpaths []string, err error) {
	archive, err := zip.OpenReader(zippath)
	if err != nil {
		return nil, err
	}
	defer archive.Close()

	for _, f := range archive.File {

		// Store filename/path for returning and using later on
		fpath := filepath.Join(dirpath, f.Name)

		// Check for ZipSlip. More Info: http://bit.ly/2MsjAWE
		if !strings.HasPrefix(fpath, filepath.Clean(dirpath)+string(os.PathSeparator)) {
			return fpaths, fmt.Errorf("%s: illegal file path", fpath)
		}

		fpaths = append(fpaths, fpath)

		if f.FileInfo().IsDir() {
			// Make Folder
			os.MkdirAll(fpath, os.ModePerm)
			continue
		}

		// Make File
		if err = os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return fpaths, err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return fpaths, err
		}

		rc, err := f.Open()
		if err != nil {
			return fpaths, err
		}

		_, err = io.Copy(outFile, rc)

		// Close the file without defer to close before next iteration of loop
		outFile.Close()
		rc.Close()

		if err != nil {
			return fpaths, err
		}
	}
	return fpaths, nil
}
