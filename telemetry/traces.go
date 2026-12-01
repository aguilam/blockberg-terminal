package telemetry

import "go.opentelemetry.io/otel"

var HTracer = otel.Tracer("blockberg-terminal/handlers")
var DTracer = otel.Tracer("blockberg-terminal/db")
