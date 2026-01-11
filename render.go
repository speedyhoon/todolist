package todolist

import (
	"github.com/andybalholm/brotli"
	"github.com/speedyhoon/cnst"
	"github.com/speedyhoon/cnst/mime"
	"github.com/speedyhoon/ext"
	"html/template"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

const (
	dirHTML = "html"
)

func render(w http.ResponseWriter, p page) {
	// Brotli compress response, even if AcceptEncoding doesn't contain "br".
	wz := compressResponse{
		WriteCloser:    brotli.NewWriterLevel(w, brotli.BestCompression),
		ResponseWriter: w,
	}
	defer func() {
		if err := wz.WriteCloser.Close(); err != nil {
			log.Println(err)
		}
	}()

	// Add HTTP headers so browsers don't cache the HTML resource because it may contain different content every request.
	headers(wz, p.StatusCode, mime.HTML, nocache, cnst.Brotli)

	//#ifdef DEBUG
	var err error
	tmpl8, err := template.New("").Funcs(tempFuncs).ParseFiles(
		filepath.Join(dirHTML, strings.ToLower(p.Title)+ext.GoHTML),
	)
	if err != nil {
		inf.Println(err)
		http.Error(wz, err.Error(), http.StatusInternalServerError)
		return
	}
	//#endif

	if err = tmpl8.ExecuteTemplate(wz, p.template, p); err != nil {
		inf.Println(err)
		http.Error(wz, err.Error(), http.StatusInternalServerError)
	}
}

type compressResponse struct {
	io.WriteCloser
	http.ResponseWriter
}

func (w compressResponse) Write(b []byte) (int, error) {
	return w.WriteCloser.Write(b)
}
