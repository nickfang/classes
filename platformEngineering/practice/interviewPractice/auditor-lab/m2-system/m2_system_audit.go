//go:build linux

package main

import (
   "fmt"
   "os"
   "path/filepath"
   "strconv"
   "strings"
)

func auditProcesses() {
   entries, _ := os.ReadDir("/proc")
   for _, e := range entries {
      pid, err := strconv.Atoi(e.Name())
      if err != nil {
         continue
      }
      comm, _ := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
      statm, _ := os.ReadFile(filepath.Join("/proc", e.Name(), "statm"))
      fields := strings.Fields(string(statm))
      rssPages := "0"
      if len(fields) > 1 {
         rssPages = fields[1]
      }
      fmt.Printf("pid=%d comm=%s rss_pages=%s\n", pid, strings.TrimSpace(string(comm)), rssPages)
   }
}

func auditOpenFDs(pid int) {
   dir := filepath.Join("/proc", strconv.Itoa(pid), "fd")
   fds, _ := os.ReadDir(dir)
   for _, fd := range fds {
      target, _ := os.Readlink(filepath.Join(dir, fd.Name()))
      fmt.Printf("pid=%d fd=%s -> %s\n", pid, fd.Name(), target)
   }
}

func main() {
   auditProcesses()
   auditOpenFDs(os.Getpid())
}
