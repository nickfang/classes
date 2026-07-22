// file: m3/client/main.go
package main

import (
   "context"
   "io"
   "log"
   "net/http"
   
   "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
   "go.opentelemetry.io/otel"
   
   "otel-lab/m3/telemetry"
)

func main() {
   shutdown, err := telemetry.Init()
   if err != nil {
      log.Fatal(err)
   }
   defer shutdown(context.Background())

   // start the root span; its context is what the request will carry.
   ctx, span := otel.Tracer("order-client").Start(context.Background(), "place order")
   defer span.End()

   // otelhttp.NewTransport injects traceparent from ctx into the request.
   client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
   req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8080/order", nil)
   resp, err := client.Do(req)
   if err != nil {
      log.Fatal(err)
   }
   defer resp.Body.Close()

   body, _ := io.ReadAll(resp.Body)
   log.Printf("server said: %s", body)
}

