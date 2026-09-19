package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
)

type TraceContext struct {
	TraceID string
	SpanID  string
	Sampled bool
}

func NewTraceContext() (TraceContext, error) {
	traceID, spanID, err := GenerateTracingIDs()

	if err != nil {
		return TraceContext{}, err
	}

	traceContext := TraceContext{
		TraceID: traceID,
		SpanID:  spanID,
	}

	return traceContext, nil
}

func GenerateTracingIDs() (traceID string, spanID string, err error) {
	traceID, err = GenerateTraceID()
	if err != nil {
		return
	}

	spanID, err = GenerateSpanID()
	if err != nil {
		return
	}

	return
}

func GenerateTraceID() (string, error) {
	traceBytes := make([]byte, 16)

	if _, err := rand.Read(traceBytes); err != nil {
		return "", fmt.Errorf("failed to read random bytes for trace ID: %w", err)
	}

	if isZero(traceBytes) {
		traceBytes[15] = 0x01
	}

	return hex.EncodeToString(traceBytes), nil
}

func GenerateSpanID() (string, error) {
	spanBytes := make([]byte, 8)

	if _, err := rand.Read(spanBytes); err != nil {
		return "", fmt.Errorf("failed to read random bytes for span ID: %w", err)
	}

	if isZero(spanBytes) {
		spanBytes[7] = 0x01
	}

	return hex.EncodeToString(spanBytes), nil
}

func WithTraceContext(ctx context.Context, tc TraceContext) context.Context {
	return context.WithValue(ctx, traceContextKey, tc)
}

func GetTraceContext(ctx context.Context) (TraceContext, bool) {
	tc, ok := ctx.Value(traceContextKey).(TraceContext)
	return tc, ok
}

func MustGetTraceContext(ctx context.Context) TraceContext {
	tc, ok := GetTraceContext(ctx)

	if !ok {
		panic("no trace context to retrive")
	}

	return tc
}

func ParseTraceparent(header string) TraceContext {
	if header == "" {
		return TraceContext{}
	}

	parts := strings.Split(header, "-")
	if len(parts) != 4 {
		return TraceContext{}
	}

	return TraceContext{
		TraceID: parts[1],
		SpanID:  parts[2],
		Sampled: parts[3] == "01",
	}
}

func isZero(bytes []byte) bool {
	for _, b := range bytes {
		if b != 0 {
			return false
		}
	}

	return true
}
