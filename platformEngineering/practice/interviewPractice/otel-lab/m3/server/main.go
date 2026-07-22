// file: m3/server/main.go
package main

import (
   "context"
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
   
   tracer := otel.Tracer("order-server")
   
   mux := http.NewServeMux()
   mux.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
      // r.Context() already carries the caller's trace: otelhttp (below)
      // extracted it from the incoming traceparent header.
      _, span := tracer.Start(r.Context(), "handle /order")
      defer span.End()
      _, _ = w.Write([]byte("ok\n"))
   })

   //otelhttp.NewHandler extracts traceparent and open a server span as a child of the caller's son
   log.Println("server listening on :8080")
   log.Fatal(http.ListenAndServe(":8080", otelhttp.NewHandler(mux, "order-server")))
}
   
