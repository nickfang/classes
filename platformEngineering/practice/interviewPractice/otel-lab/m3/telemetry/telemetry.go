// file: m3/telemetry/telemetry.go
package telemetry

import (
   "context"

   "go.opentelemetry.io/otel"
   // "go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
   "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
   "go.opentelemetry.io/otel/propagation"
   sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Init registers a global TracerProvider (spans -> stdout, pretty-printed) and the W3C traceparent propagator. It returns a shutdown func to flush on exit.
func Init() (func(context.Context) error, error) {
   // exp, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
   exp, err := otlptracegrpc.New(context.Background(),
      otlptracegrpc.WithEndpoint("localhost:4317"),
      otlptracegrpc.WithInsecure(), // lab only;  use TLS in prod
   )
   if err != nil {
      return nil, err
   }
   tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp))
   otel.SetTracerProvider(tp)
   otel.SetTextMapPropagator(propagation.TraceContext{})
   return tp.Shutdown, nil
}

