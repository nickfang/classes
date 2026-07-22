// file: main.go
package main

import (
   "context"
   "log"
   "time"
   "errors"
   
   "go.opentelemetry.io/otel"
   "go.opentelemetry.io/otel/attribute"
   "go.opentelemetry.io/otel/codes"
   "go.opentelemetry.io/otel/trace"
   "go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
   sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// newTracerProvider wires an exporter into a provider.  Called once at startup.
func newTracerProvider() (*sdktrace.TracerProvider, error) {
   exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
   if err != nil {
      return nil, err
   }
   // With Batcher batches spans before export - the production span processor.
   tp := sdktrace.NewTracerProvider(
      sdktrace.WithBatcher(exporter, sdktrace.WithBatchTimeout(time.Second)),
   )
   return tp, nil
}

func handleOrder(ctx context.Context, tracer trace.Tracer, orderID string) error {
   ctx, span := tracer.Start(ctx, "handleOrder")
   defer span.End()
   span.SetAttributes(attribute.String("order.id", orderID)) // semantic attribute
   
   if err := validate(ctx, tracer, orderID); err != nil {
      // Record the error ON the span and mark it failed
      span.RecordError(err)
      span.SetStatus(codes.Error, "validateion failed")
      return err
   }
   charge(ctx, tracer, orderID)
   return nil
}

func validate(ctx context.Context, tracer trace.Tracer, id string) error {
   _, span := tracer.Start(ctx, "validate") // child of handleOrder via ctx
   defer span.End()

   if id == "" {
      return errors.New("empty order id")
   }
   return nil
}

func charge(ctx context.Context, tracer trace.Tracer, id string) {
   _, span := tracer.Start(ctx, "charge") // sibling of validate
   defer span.End()
   span.SetAttributes(attribute.Float64("amount.usd", 42.00))
}

func main() {
   tp, err := newTracerProvider()
   if err != nil {
      log.Fatal(err)
   }
   // Register globally, and flush on shutdown so batched spans are not lost.
   otel.SetTracerProvider(tp)
   defer func() { _ = tp.Shutdown(context.Background()) }()

   tracer := otel.Tracer("otel-lab")
   
   err = handleOrder(context.Background(), tracer, "A-100")
   if err != nil {
      log.Fatal(err)
   }

   // Your first span.
   // ctx, span := tracer.Start(context.Background(), "startup")
   // time.Sleep(20 * time.Millisecond) // pretend work
   // span.End()
   // _ = ctx

   log.Println("emitted on span; watch stdout for the JSON")
}

