package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func perfEnabled() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("SPARK_PROFILE")))
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func logPerf(label string, startedAt time.Time, kv ...interface{}) {
	if !perfEnabled() {
		return
	}

	fields := make([]string, 0, len(kv)/2)
	for index := 0; index+1 < len(kv); index += 2 {
		fields = append(fields, fmt.Sprintf("%v=%v", kv[index], kv[index+1]))
	}

	if len(fields) == 0 {
		log.Printf("[perf] label=%s duration_ms=%d", label, time.Since(startedAt).Milliseconds())
		return
	}

	log.Printf("[perf] label=%s duration_ms=%d %s", label, time.Since(startedAt).Milliseconds(), strings.Join(fields, " "))
}
