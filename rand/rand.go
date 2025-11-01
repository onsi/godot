package rand

import (
	"math"
	"math/bits"

	gorand "golang.org/x/exp/rand"
	"gonum.org/v1/gonum/stat/distuv"
	fastrand "pgregory.net/rand"
)

type Rand interface {
	Int31n(n int32) int32
	Int63n(n int64) int64
	Intn(n int) int
	Perm(n int) []int
	Shuffle(n int, swap func(i, j int))
	Seed(seed uint64)
	Uint64() uint64
	Uint32() uint32
	Float64() float64
}

type FastRand interface {
	Rand
	MarshalBinary() ([]byte, error)
}

func NewGoRand(seed uint64) Rand {
	return gorand.New(gorand.NewSource(seed))
}

func NewFastRand(seed uint64) FastRand {
	return fastrand.New(seed)
}

func UnmarshalFastRand(data []byte) (FastRand, error) {
	r := fastrand.New(0)
	err := r.UnmarshalBinary(data)
	return r, err
}

func Binomial(r Rand, N int, p float64) int {
	return int(distuv.Binomial{N: float64(N), P: p, Src: r}.Rand())
}

func Multinomial(r Rand, N int, p []float64) []int {
	k := len(p)
	out := make([]int, k)
	rho := 1.0
	s := N
	for i := 0; i < k-1; i++ {
		if rho > 0 {
			out[i] = Binomial(r, s, p[i]/rho)
		} else {
			out[i] = 0
		}
		s = s - out[i]
		rho = rho - p[i]
	}
	out[k-1] = s
	return out
}

func Geometric(r Rand, p float64) int {
	return int(math.Ceil(math.Log(r.Float64()) / math.Log(1-p)))
}

func GeometricL1p(r Rand, l1p float64) int {
	return int(math.Ceil(math.Log(r.Float64()) / l1p))
}

func OneInt(r Rand, N uint16) int {
	return int(uint16((uint32(N) * uint32(uint16(r.Uint32()))) >> 16))
}

func FourInts(r Rand, N uint16) (int, int, int, int) {
	n := r.Uint64()
	return int(uint16((uint32(N) * uint32(uint16(n))) >> 16)),
		int(uint16((uint32(N) * uint32(uint16(n>>16))) >> 16)),
		int(uint16((uint32(N) * uint32(uint16(n>>32))) >> 16)),
		int(uint16((uint32(N) * uint32(uint16(n>>48))) >> 16))
}

func FourIntsWithFourRanges(r Rand, N1, N2, N3, N4 uint16) (int, int, int, int) {
	n := r.Uint64()
	return int(uint16((uint32(N1) * uint32(uint16(n))) >> 16)),
		int(uint16((uint32(N2) * uint32(uint16(n>>16))) >> 16)),
		int(uint16((uint32(N3) * uint32(uint16(n>>32))) >> 16)),
		int(uint16((uint32(N4) * uint32(uint16(n>>48))) >> 16))
}

func FastPerm(r Rand, p []int) {
	//an inline random number generator taken from pgregory.net/rand
	randA := r.Uint64() //new seed every time
	randB := randA
	randC := randA
	randW := uint64(1)

	//inline all the variables to avoid stack allocations in the loop
	var randNum uint64
	var a, b, c, d int

	i := 1
	var i1, i2, i3 int
	n := int(len(p))
	for ; i <= n-4; i += 4 {
		//an inline random number generator taken from pgregory.net/rand
		randNum = randA + randB + randW
		randW++
		randA, randB, randC = randB^(randB>>11), randC+(randC<<3), bits.RotateLeft64(randC, 24)+randNum

		i1, i2, i3 = i+1, i+2, i+3
		a = int(uint16((uint32(i) * uint32(uint16(randNum))) >> 16))
		b = int(uint16((uint32(i1) * uint32(uint16(randNum>>16))) >> 16))
		c = int(uint16((uint32(i2) * uint32(uint16(randNum>>32))) >> 16))
		d = int(uint16((uint32(i3) * uint32(uint16(randNum>>48))) >> 16))

		p[i] = p[a]
		p[a] = i
		p[i1] = p[b]
		p[b] = i1
		p[i2] = p[c]
		p[c] = i2
		p[i3] = p[d]
		p[d] = i3
	}
	for ; i < n; i++ {
		j := OneInt(r, uint16(i))
		p[i] = p[j]
		p[j] = i
	}
}

func FastPermV1(r Rand, p []int) {
	i := 1
	n := int(len(p))
	for ; i <= n-4; i += 4 {
		a, b, c, d := FourIntsWithFourRanges(r, uint16(i), uint16(i+1), uint16(i+2), uint16(i+3))
		p[i] = p[int(a)]
		p[int(a)] = i
		p[i+1] = p[int(b)]
		p[int(b)] = i + 1
		p[i+2] = p[int(c)]
		p[int(c)] = i + 2
		p[i+3] = p[int(d)]
		p[int(d)] = i + 3
	}
	for ; i < n; i++ {
		j := OneInt(r, uint16(i))
		p[i] = p[j]
		p[j] = i
	}
}

func PickSubsetWithoutReplacement(r Rand, numPicks, N int) []int {
	out := make([]int, numPicks)
	has := make(map[int]bool, numPicks)

	for i := 0; i < numPicks; i++ {
		x := r.Intn(N)
		for has[x] {
			x++
			if x == N {
				x = 0
			}
		}
		has[x] = true
		out[i] = x
	}
	return out
}
