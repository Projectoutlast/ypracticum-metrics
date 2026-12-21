package middleware

import (
	"compress/gzip"
	"io"
	"mime"
	"net/http"
	"strings"
)

type gzipWriter struct {
	http.ResponseWriter
	writer      *gzip.Writer
	wroteHeader bool
}

func (w *gzipWriter) Write(data []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}

	if w.writer != nil {
		return w.writer.Write(data)
	}

	return w.ResponseWriter.Write(data)
}

func (w *gzipWriter) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}

	w.wroteHeader = true

	headers := w.Header()

	contentType, _, err := mime.ParseMediaType(headers.Get("Content-Type"))

	if err == nil && (contentType == "application/json" || contentType == "text/html") {
		headers.Set("Content-Encoding", "gzip")
		headers.Del("Content-Length")

		w.writer = gzip.NewWriter(w.ResponseWriter)
	}

	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *gzipWriter) Close() error {
	if w.writer == nil {
		return nil
	}

	return w.writer.Close()
}

type gzipReader struct {
	io.ReadCloser
	reader *gzip.Reader
}

func newGzipReader(r io.ReadCloser) (*gzipReader, error) {
	reader, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}

	return &gzipReader{ReadCloser: r, reader: reader}, nil
}

func (r *gzipReader) Read(data []byte) (int, error) {
	return r.reader.Read(data)
}

func (r *gzipReader) Close() error {
	if r.reader == nil {
		return nil
	}

	if err := r.reader.Close(); err != nil {
		return err
	}

	if err := r.ReadCloser.Close(); err != nil {
		return err
	}

	return nil
}

func (m *Middleware) GzipHandle(next http.Handler) http.Handler {
	gzipFn := func(w http.ResponseWriter, r *http.Request) {
		ow := w

		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			cw := &gzipWriter{ResponseWriter: w}
			ow = cw

			defer cw.Close()
		}

		contentEncoding := r.Header.Get("Content-Encoding")
		sendsGzip := strings.Contains(contentEncoding, "gzip")

		if sendsGzip {
			r.Header.Set("Content-Encoding", "gzip")

			cr, err := newGzipReader(r.Body)
			if err != nil {
				m.lg.Error("middleware - GzipHandle - newGzipReader: ", "error", err)

				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			r.Body = cr

			defer cr.Close()
		}

		next.ServeHTTP(ow, r)
	}

	return http.HandlerFunc(gzipFn)
}
