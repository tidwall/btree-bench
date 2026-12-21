package main

import (
	"cmp"

	"github.com/dronnix/bwarr"
	"github.com/tidwall/btree-bench/tools/support"
)

func bench0[T support.KeyType]() {
	var b *bwarr.BWArr[T]
	support.Bench(
		func() { b = bwarr.New(cmp.Compare[T], 0) },
		func(key T) { b.Insert(key) },
		func(key T) { support.Assert2(b.Get(key)) },
	)
}

func main() {
	bench0[int32]()
	bench0[uint64]()
	bench0[string]()
}
