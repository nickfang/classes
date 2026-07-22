// file: bpf/updcount.c
//go:build ignore

#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>

char __license[] SEC("license") = "Dual MIT/GPL";

struct event {
   __u32 pid;
};

// A BPF ring buffer: the kernel-to-userspace event channel (kernel 5.8+)
struct {
   __uint(type, BPF_MAP_TYPE_RINGBUF);
   __uint(max_entries, 1 << 24);
} events SEC(".maps");

// kprobe on udp_sendmsg: fires for each outbound UDP datagram.
// ctx is opaque (void *) because we only count. Reading the kernel
// function's arguments would need <bpf/bpf_tracing.h> and the PI_REGS
// macros with a target-arch define; that is the depth-two step below
SEC("kprobe/udp_sendmsg")
int kprobe_udp_sendmsg(void *ctx) {
   struct event *e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
   if (!e)
      return 0;
   e->pid = bpf_get_current_pid_tgid() >> 32;
   bpf_ringbuf_submit(e, 0);
   return 0;
}
