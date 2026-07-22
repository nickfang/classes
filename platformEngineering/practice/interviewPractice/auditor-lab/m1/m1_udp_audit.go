package main

import (
   "encoding/binary"
   "fmt"
   "log"
   "net"

   "golang.org/x/sys/unix"   
)

func htons(i uint16) uint16 { return (i<<8)&0xff00 | i>>8 }

func main() {
   // AF_PACKET + SOCK_RAW + ETH_P_ALL = every frame, all protocols.
   fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW, int(htons(unix.ETH_P_ALL)))
   if err != nil {
      log.Fatalf("socket: %v (are you root?)", err)
   }
   defer unix.Close(fd)

   buf := make([]byte, 65536)
   fmt.Println("network auditor (userspace) listening for UDP...")

   for {
      n, _, err := unix.Recvfrom(fd, buf, 0)
      if err != nil {
         log.Printf("recvfrom: %v", err)
      }
      auditFrame(buf[:n])
   }
}

// auditFrame parses Ethernet -> IPv4 -> UDP and records a line per UDP datagram.
func auditFrame(frame []byte) {
   if len(frame) < 14 {
      return
   }
   etherType := binary.BigEndian.Uint16(frame[12:14])
   if etherType != 0x0800 {
      return
   }
   ip := frame[14:]
   if len(ip) < 20 {
      return
   }
   ihl := int(ip[0]&0x0f) * 4 // IPv4 header length in bytes
   proto := ip[9]
   if proto != 17 {
      return
   }
   src := net.IP(ip[12:16])
   dst := net.IP(ip[16:20])
   udp := ip[ihl:]
   if len(udp) < 9 {
      return
   }
   sport := binary.BigEndian.Uint16(udp[0:2])
   dport := binary.BigEndian.Uint16(udp[2:4])
   length := binary.BigEndian.Uint16(udp[4:6])

   // One audit record. In M4 this becomes a structured JSON line.
   fmt.Printf("UDP %s:%d -> %s: %d (%d bytes)\n", src, sport, dst, dport, length)
}

