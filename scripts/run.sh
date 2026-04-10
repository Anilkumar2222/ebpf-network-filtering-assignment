#!/bin/bash
echo "Run using sudo and attach XDP manually:"
echo "ip link set dev eth0 xdp obj problem1/drop_port_kern.o"