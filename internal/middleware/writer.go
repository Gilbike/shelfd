package middleware

import "net/http"

type LoggingHttpWriter struct {
	w      http.ResponseWriter
	status int
}

// Header implements [http.ResponseWriter].
func (l *LoggingHttpWriter) Header() http.Header {
	return l.w.Header()
}

// Write implements [http.ResponseWriter].
func (l *LoggingHttpWriter) Write(data []byte) (int, error) {
	return l.w.Write(data)
}

// WriteHeader implements [http.ResponseWriter].
func (l *LoggingHttpWriter) WriteHeader(statusCode int) {
	l.w.WriteHeader(statusCode)
	l.status = statusCode
}

func (l *LoggingHttpWriter) Status() int {
	return l.status
}

func NewHttpWriter(w http.ResponseWriter) *LoggingHttpWriter {
	return &LoggingHttpWriter{
		w: w,
	}
}
