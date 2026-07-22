// file: report.go
package main

import (
   "encoding/json"
   "os"
   "time"
)

type AuditRecord struct {
   Time     time.Time   `json:"time"`
   Auditor  string      `json:"auditor"` // "network" | "system" | "fs"
   Subject  string      `json:"subject"` // pid, path, or 5-tuple
   Action   string      `json:"action"` // "udp_send", "file_write", ...
   Detail   string      `json:"detaiil,omitempty"`
}

func emit(r AuditRecord) {
   r.Time = time.Now().UTC()
   _ = json.NewEncoder(os.Stdout).Encode(r) // stdout -> collected by the platform
}
      
