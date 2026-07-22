// 
//go:build linux

package main

import (
   "log"
   "os"
   
   "github.com/fsnotify/fsnotify"
)

func main() {
   path := "."
   if len(os.Args) > 1 {
      path = os.Args[1]
   }
   auditPath(path)
}

func auditPath(path string) {
   w, err := fsnotify.NewWatcher()
   if err != nil {
      log.Fatal(err)
   }
   defer w.Close()

   if err := w.Add(path); err != nil {
      log.Fatal(err)
   }
   log.Printf("filesystem auditor watching %s", path)

   for {
      select {
         case ev := <-w.Events:
            // Op is bitmask: Create, Write, Remove, Rename, Chmod
            log.Printf("fs-audit: %s %s", ev.Op, ev.Name)
         case err := <- w.Errors:
            log.Printf("fs-audit err: %v", err)
      }
   }
}



