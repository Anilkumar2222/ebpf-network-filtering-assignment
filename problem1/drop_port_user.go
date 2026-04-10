package main

import (
	"log"

	"github.com/cilium/ebpf"
)

func main() {
	spec, err := ebpf.LoadCollectionSpec("drop_port_kern.o")
	if err != nil {
		log.Fatal(err)
	}

	coll, err := ebpf.NewCollection(spec)
	if err != nil {
		log.Fatal(err)
	}

	portMap := coll.Maps["port_map"]

	key := uint32(0)
	port := uint32(4040) // configurable

	err = portMap.Update(&key, &port, ebpf.UpdateAny)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Blocking TCP port:", port)
}
