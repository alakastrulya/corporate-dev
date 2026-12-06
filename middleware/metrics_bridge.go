package middleware

import (
	"expvar"
	"fmt"
	"net/http"
	"strconv"
)

// Простой конвертер expvar → Prometheus format
func ExpvarToPrometheus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")

	expvar.Do(func(kv expvar.KeyValue) {
		switch v := kv.Value.(type) {

		case *expvar.Int:
			fmt.Fprintf(w, "%s %d\n", sanitize(kv.Key), v.Value())

		case *expvar.Float:
			fmt.Fprintf(w, "%s %f\n", sanitize(kv.Key), v.Value())

		case *expvar.Map:
			// Мапы expvar — сложные, но поддержим простые ключи
			v.Do(func(inner expvar.KeyValue) {
				if f, ok := inner.Value.(*expvar.Float); ok {
					fmt.Fprintf(w, "%s_%s %f\n", sanitize(kv.Key), sanitize(inner.Key), f.Value())
				}
				if i, ok := inner.Value.(*expvar.Int); ok {
					fmt.Fprintf(w, "%s_%s %d\n", sanitize(kv.Key), sanitize(inner.Key), i.Value())
				}
			})

		default:
			// Пропускаем JSON/строки
		}
	})
}

// Prometheus не принимает точки и пробелы
func sanitize(key string) string {
	key = strconv.Quote(key)
	return key
}
