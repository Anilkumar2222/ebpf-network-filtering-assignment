BPF_CLANG = clang
BPF_CFLAGS = -O2 -g -target bpf -D__TARGET_ARCH_x86 -I/usr/include/x86_64-linux-gnu

all:
	$(BPF_CLANG) $(BPF_CFLAGS) -c drop_port_kern.c -o drop_port_kern.o

clean:
	rm -f drop_port_kern.o