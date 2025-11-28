package files

// Helper tools for handling files

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ---------------------------------------------------------------------
// List files, with possibility of filtering the list

// FilesFilterFunc represents a function used to filter files by name
type FilesFilterFunc func(info os.FileInfo) bool

func nofilter(info os.FileInfo) bool { return true }

// GetExtensionFilter returns a FilesFilterFunc that can be used to
// filter files with the specified extension
func GetExtensionFilter(ext string) FilesFilterFunc {
	dotext := fmt.Sprintf(".%s", ext)
	return func(info os.FileInfo) bool {
		return filepath.Ext(info.Name()) == dotext
	}
}

// Common filters
var (
	// FilesCSVFilter is a filter function for csv extension files
	FilesCSVFilter = GetExtensionFilter("csv")
	// FilesJSONFilter is a filter function for json extension files
	FilesJSONFilter = GetExtensionFilter("json")
)

// ListFilenamesWithFilter returns the names of files in dirpath that satisfy
// the filter
func ListFilenamesWithFilter(dirpath string, filter FilesFilterFunc) ([]string, error) {
	entries, err := os.ReadDir(dirpath)
	if err != nil {
		return nil, err
	}
	infos := make([]fs.FileInfo, len(entries))
	for i, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		infos[i] = info
	}

	var list []string
	for _, fileinfo := range infos {
		if filter(fileinfo) {
			list = append(list, fileinfo.Name())
		}
	}
	return list, nil
}

// ListFilenames returns the names of files in dirpath (no filter)
func ListFilenames(dirpath string) ([]string, error) {
	return ListFilenamesWithFilter(dirpath, nofilter)
}

// ---------------------------------------------------------------------
// Check existency

// PathExists returns true if the path exists, and false otherwize. In
// the case where the file is considered as not existing, the err can
// help you to check the actual reason (maybe it exists but can not be
// reached). Even if the file exists, there could have an error, then
// check bool AND error results.
func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, err
	}
	return true, err
}

// CheckAndMakeDir check if the directory exists and creates it with all its
// tree structure if not.
func CheckAndMakeDir(dpath string) error {
	exists, err := PathExists(dpath)
	if exists && err != nil {
		return err
	}
	if !exists {
		err = os.MkdirAll(dpath, os.ModePerm)
		if err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------
// File content comparison

// FileCompare return true if the files have the same content (byte to
// byte), false otherwize with an error indicating the differences
func FileCompare(fpath1, fpath2 string) (bool, error) {
	f1, err := os.ReadFile(fpath1)
	if err != nil {
		return false, err
	}

	f2, err := os.ReadFile(fpath2)
	if err != nil {
		return false, err
	}

	return bytes.Equal(f1, f2), nil
}

func FileCompareToString(fpath, str string, trim bool) (bool, error) {
	content, err := FileContent(fpath, trim)
	if err != nil {
		return false, err
	}
	if trim {
		str = strings.Trim(str, TrimCutSet)
	}
	if content != str {
		return false, fmt.Errorf("the file content is different from reference string")
	}
	return true, nil
}
