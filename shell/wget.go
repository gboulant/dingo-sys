package shell

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Wget is a wget-like command. It downloads the file localized on the network
// by the given urlpath into the local directory specified by dirpath. The
// output variable path is set to the local path of the downloaded file. The
// function creates the target directory if it does not exist yet.
func Wget(urlpath string, dirpath string) (path string, err error) {
	stream, err := url.Parse(urlpath)
	if err != nil {
		return "", err
	}
	fname := filepath.Base(stream.Path)

	// Create the target directory if not exists
	if err = os.MkdirAll(dirpath, os.ModePerm); err != nil {
		return "", err
	}

	// Open the local file to write the downloaded data into
	path = filepath.Join(dirpath, fname)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	checkStatus := http.Client{
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			r.URL.Opaque = r.URL.Path
			return nil
		},
	}
	response, err := checkStatus.Get(urlpath)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	filesize := response.ContentLength
	go func() {
		n, err := io.Copy(file, response.Body)
		if n != filesize {
			fmt.Println("Truncated")
		}
		if err != nil {
			fmt.Printf("Error: %v", err)
		}
	}()

	countSize := int64(filesize / 1000)
	bar := NewProgressBar(countSize)
	var fi os.FileInfo
	for fi == nil || fi.Size() < filesize {
		fi, _ = file.Stat()
		bar.Update(fi.Size() / 1000)
		time.Sleep(10 * time.Millisecond)
	}
	bar.Finish()

	return path, nil
}
