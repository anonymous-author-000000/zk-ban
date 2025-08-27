package main

import (
	"fmt"

	"github.com/XXXX-1/zk-ban/bench/latency"
	"github.com/XXXX-1/zk-ban/bench/latency/utils/usefulbench"
)

const COUNT = 20

func main() {
	bb := usefulbench.New(COUNT)
	latency.BenchmarkCompare(bb)

	bb.SaveJson("compare-bench.json")
	fmt.Printf("%v\n", bb.ResultJson())
}
