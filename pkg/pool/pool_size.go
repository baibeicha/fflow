package pool

import (
	"runtime"
)

var SizeMultiplier = 20
var Size = runtime.NumCPU()

func GetPoolSize() int {
	return Size * SizeMultiplier
}
