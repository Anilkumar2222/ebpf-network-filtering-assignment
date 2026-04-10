#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>

SEC("cgroup/connect4")
int restrict_process(struct bpf_sock_addr *ctx) {
    char comm[16];
    bpf_get_current_comm(&comm, sizeof(comm));

    if (__builtin_memcmp(comm, "myprocess", 9) == 0) {
        if (ctx->user_port != __constant_htons(4040)) {
            return 0; // DROP
        }
    }

    return 1; // ALLOW
}

char _license[] SEC("license") = "GPL";