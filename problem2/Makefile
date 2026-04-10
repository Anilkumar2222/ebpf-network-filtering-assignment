BPF_CLANG = clang
BPF_CFLAGS = -O2 -g -target bpf

all: restrict_process.o

restrict_process.o: restrict_process.c
	$(BPF_CLANG) $(BPF_CFLAGS) -c restrict_process.c -o restrict_process.o

clean:
	rm -f restrict_process.o