package random

import (
	"math/rand/v2"
	"time"
)

func GenerateSixDigitOtp() int {
	rng := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0))
	return rng.IntN(900000) + 100000
}
