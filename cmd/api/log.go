package main

import (
	"context"
	"log/slog"
)

type TraceHandler struct {
	slog.Handler
}

func NewTraceHandler(h slog.Handler) *TraceHandler {
	return &TraceHandler{Handler: h}
}

func (h *TraceHandler) Handle(ctx context.Context, r slog.Record) error {
	if traceContext, ok := GetTraceContext(ctx); ok {
		r.AddAttrs(slog.String("traceID", traceContext.TraceID), slog.String("spanID", traceContext.SpanID))
	}

	return h.Handler.Handle(ctx, r)
}
