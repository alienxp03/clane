package metrics

import (
	"bufio"
	"encoding/json"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"clane/internal/model"
)

const maxScanToken = 1024 * 1024

func ComputeMetrics(path string, fingerprint string, now time.Time) (model.Metrics, error) {
	file, err := os.Open(path)
	if err != nil {
		return model.Metrics{}, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return model.Metrics{}, err
	}

	var (
		inputTokens       int64
		outputTokens      int64
		cacheCreateTokens int64
		cacheReadTokens   int64
		firstTS           time.Time
		lastTS            time.Time
		haveTS            bool
		models            = map[string]struct{}{}
	)

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maxScanToken)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(line), &payload); err != nil {
			continue
		}
		if ts, ok := extractTimestamp(payload); ok {
			if !haveTS || ts.Before(firstTS) {
				firstTS = ts
			}
			if !haveTS || ts.After(lastTS) {
				lastTS = ts
			}
			haveTS = true
		}
		usage := extractUsage(payload)
		if usage.model != "" {
			models[usage.model] = struct{}{}
		}
		inputTokens += usage.inputTokens
		outputTokens += usage.outputTokens
		cacheCreateTokens += usage.cacheCreateTokens
		cacheReadTokens += usage.cacheReadTokens
	}
	if err := scanner.Err(); err != nil {
		return model.Metrics{}, err
	}

	if !haveTS {
		firstTS = info.ModTime()
		lastTS = info.ModTime()
	}

	duration := int64(lastTS.Sub(firstTS).Seconds())
	if duration < 0 {
		duration = 0
	}

	modelsList := make([]string, 0, len(models))
	for modelName := range models {
		modelsList = append(modelsList, modelName)
	}
	sort.Strings(modelsList)

	return model.Metrics{
		DurationSec:       duration,
		Models:            modelsList,
		InputTokens:       inputTokens,
		OutputTokens:      outputTokens,
		CacheCreateTokens: cacheCreateTokens,
		CacheReadTokens:   cacheReadTokens,
		LastComputedAt:    now.Unix(),
		Fingerprint:       fingerprint,
	}, nil
}

type usageData struct {
	inputTokens       int64
	outputTokens      int64
	cacheCreateTokens int64
	cacheReadTokens   int64
	model             string
}

func extractUsage(payload map[string]any) usageData {
	usage := usageData{}
	if usageMap, ok := getMap(payload, "message", "usage"); ok {
		usage = mergeUsage(usage, usageMap)
		usage.model = pickModel(payload, "message", "model")
		return usage
	}
	if usageMap, ok := getMap(payload, "usage"); ok {
		usage = mergeUsage(usage, usageMap)
		usage.model = pickModel(payload, "model")
		return usage
	}

	usage.model = pickModel(payload, "model")
	return usage
}

func mergeUsage(base usageData, usageMap map[string]any) usageData {
	base.inputTokens += readToken(usageMap, "input_tokens", "prompt_tokens")
	base.outputTokens += readToken(usageMap, "output_tokens", "completion_tokens")
	base.cacheCreateTokens += readToken(usageMap, "cache_creation_input_tokens", "cache_create_tokens")
	base.cacheReadTokens += readToken(usageMap, "cache_read_input_tokens", "cache_read_tokens", "cached_tokens")
	return base
}

func pickModel(payload map[string]any, path ...string) string {
	if len(path) == 0 {
		return ""
	}
	if value, ok := getString(payload, path...); ok {
		return value
	}
	return ""
}

func readToken(data map[string]any, keys ...string) int64 {
	for _, key := range keys {
		if value, ok := data[key]; ok {
			if number, ok := toInt64(value); ok {
				return number
			}
		}
	}
	return 0
}

func extractTimestamp(payload map[string]any) (time.Time, bool) {
	keys := [][]string{
		{"timestamp"},
		{"created_at"},
		{"createdAt"},
		{"time"},
		{"created"},
		{"ts"},
	}
	for _, path := range keys {
		if value, ok := getValue(payload, path...); ok {
			if ts, ok := parseTimeValue(value); ok {
				return ts, true
			}
		}
	}
	return time.Time{}, false
}

func parseTimeValue(value any) (time.Time, bool) {
	switch v := value.(type) {
	case string:
		if ts, err := time.Parse(time.RFC3339Nano, v); err == nil {
			return ts, true
		}
		if ts, err := time.Parse(time.RFC3339, v); err == nil {
			return ts, true
		}
		if unix, err := strconv.ParseInt(v, 10, 64); err == nil {
			return parseUnix(unix), true
		}
	case float64:
		return parseUnix(int64(v)), true
	case int64:
		return parseUnix(v), true
	case json.Number:
		if parsed, err := v.Int64(); err == nil {
			return parseUnix(parsed), true
		}
	}
	return time.Time{}, false
}

func parseUnix(value int64) time.Time {
	if value > 1e12 {
		return time.UnixMilli(value)
	}
	return time.Unix(value, 0)
}

func getMap(payload map[string]any, path ...string) (map[string]any, bool) {
	value, ok := getValue(payload, path...)
	if !ok {
		return nil, false
	}
	m, ok := value.(map[string]any)
	return m, ok
}

func getString(payload map[string]any, path ...string) (string, bool) {
	value, ok := getValue(payload, path...)
	if !ok {
		return "", false
	}
	if str, ok := value.(string); ok {
		return str, true
	}
	return "", false
}

func getValue(payload map[string]any, path ...string) (any, bool) {
	current := any(payload)
	for _, key := range path {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = m[key]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func toInt64(value any) (int64, bool) {
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case float32:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case int32:
		return int64(v), true
	case json.Number:
		parsed, err := v.Int64()
		if err == nil {
			return parsed, true
		}
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			return parsed, true
		}
	}
	return 0, false
}
