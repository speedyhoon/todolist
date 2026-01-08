package todolist

import (
	"fmt"
	"github.com/speedyhoon/cnst"
	"github.com/speedyhoon/cnst/hdrs"
	"github.com/speedyhoon/cnst/mime"
	"github.com/speedyhoon/frm"
	"github.com/speedyhoon/session"
	"github.com/speedyhoon/vl"
	"html/template"
	"net/http"
)

func get404(pageFunc func(http.ResponseWriter, *http.Request)) {
	http.HandleFunc(urlHome,
		func(w http.ResponseWriter, r *http.Request) {
			/*if r.URL.Path != urlHome {
				errorHandler(w, r, "")
				return
			}*/
			pageFunc(w, r)
		})
}

// TODO security add Access-Control-Allow-Origin //net.tutsplus.com/tutorials/client-side-security-best-practices/
func headers(w http.ResponseWriter, statusCode int, setHeaders ...string) {
	if statusCode >= http.StatusContinue {
		w.WriteHeader(statusCode)
	}

	// The page cannot be displayed in a frame, regardless of the site attempting to do so. //developer.mozilla.org/en-US/docs/Web/HTTP/X-Frame-Options
	w.Header().Set(hdrs.XFrameOptions, cnst.Deny)
	for _, lookup := range setHeaders {
		switch lookup {
		case cache:
			w.Header().Set(hdrs.CacheControl, "public, max-age=31622400")
			w.Header().Set("Vary", hdrs.AcceptEncoding)
		case nocache:
			w.Header().Set(hdrs.CacheControl, "no-cache, no-store, must-revalidate")
			w.Header().Set(hdrs.Expires, "0")
			w.Header().Set("Pragma", cnst.NoCache)
		default:
			// Set resource content type header or set content encoding gzip header.
			if h, ok := headerOptions[lookup]; ok {
				w.Header().Set(h[0], h[1])
			}
		}
	}
}

var (
	tempFuncs = template.FuncMap{}
)

var (
	headerOptions = map[string][2]string{
		cnst.Gzip:   {hdrs.ContentEncoding, cnst.Gzip},
		cnst.Brotli: {hdrs.ContentEncoding, cnst.Brotli},
		mime.HTML:   {hdrs.ContentType, mime.HTML},
		mime.CSS:    {hdrs.ContentType, mime.CSS},
		mime.JS:     {hdrs.ContentType, mime.JS},
		mime.SVG:    {hdrs.ContentType, mime.SVG},
		mime.WEBP:   {hdrs.ContentType, mime.WEBP},
		//open:        {hdrs.CSP, "style-src 'self'"},
		//lock:        {hdrs.CSP, "default-src 'none'; style-src 'self'; script-src 'self'; connect-src ws: 'self'; img-src 'self' data:"}, // font-src 'self'
	}
)

const (
	cache   = "cache"
	nocache = "nocache"
	//open    = "o"
	//lock    = "l"
	//dateTime = "2006-01-02 15:04"
)

func post(url string, formID uint8, p func(f frm.Form) (string, error)) {
	http.HandleFunc(
		url,
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				/* 405 Method Not Allowed
				A request was made of a resource using a request method not supported by that resource; for example,
				using GET on a form which requires data to be presented via POST, or using POST on a read-only resource.
				//en.wikipedia.org/wiki/List_of_HTTP_status_codes*/
				//http.Redirect(w, r, r.Referer(), http.StatusMethodNotAllowed)

				render(w, page{
					Title:      "Error",
					StatusCode: http.StatusMethodNotAllowed,
					Data: map[string]interface{}{
						"Type": "incorrect form submission",
					},
				})

				return
			}
			f, ok := vl.IsValidRequest(r, frm.GetFields(formID))
			form := frm.Form{Action: formID, Fields: f}
			if !ok {
				redirectError(w, r, form)
				return
			}

			var redirect string
			redirect, form.Err = p(form)
			// Display any insert errors onscreen.
			if form.Err != nil {
				form.Fields[0].Focus = true
				redirectError(w, r, form)
				return
			}

			// Display default acknowledgement message using a session.
			session.Set(w, frm.Form{Action: formID}) // Don't store validated fields in session.

			if redirect == "" {
				redirect = r.Referer()
			}
			http.Redirect(w, r, redirect, http.StatusSeeOther)
		},
	)
}

func redirectError(w http.ResponseWriter, r *http.Request, f frm.Form) {
	session.Set(w, f)
	http.Redirect(w, r, fmt.Sprintf("%v#%v", r.Referer(), f.Action), http.StatusSeeOther)
}
