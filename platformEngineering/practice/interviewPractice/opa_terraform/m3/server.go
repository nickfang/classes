// file: server.go
package main

import (
   "bytes"
   "encoding/json"
   "fmt"
   "log"
   "net/http"
)

func main() {
   // demo the decision In a real service this call lives in your HTTP middleware, gating the request before the handler runs.
   ok, err := authorized("alice", "admin")
   if err != nil {
      log.Fatal(err)
   }
   fmt.Printf("alice -> admin: allowed=%v\n", ok)
}

// authorized asks the local OPA sidecar whether user may take requested_role.
func authorized(user, role string) (bool, error) {
   body, _ := json.Marshal(map[string]any{
      "input": map[string]string{"user": user, "requested_role": role},
   })
   resp, err := http.Post(
      "http://localhost:8181/v1/data/authz/allow",
      "application/json", bytes.NewReader(body),
   )
   if err != nil {
      return false, err
   }
   defer resp.Body.Close()

   var out struct{ Result bool `json:"result"` }
   if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
      return false, err
   }
   return out.Result, nil // the service enforces this; OPA only decides
}
