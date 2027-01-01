package winter2026

import (
	"os"
	"strconv"
)

var (
	buf    [1 << 16]byte
	bl, bp int
)

func readByte() byte {
	if bp == bl {
		n, _ := os.Stdin.Read(buf[:])
		if n <= 0 {
			return 0
		}
		bl, bp = n, 0
	}
	c := buf[bp]
	bp++

	return c
}

func readUint() uint32 {
	c := readByte()
	for c != 0 && c <= ' ' {
		c = readByte()
	}

	var x uint32
	for c > ' ' {
		x = x*10 + uint32(c-'0')
		c = readByte()
	}

	return x
}

func radix30[T uint32 | uint64](a []T, lo uint) []T {
	tmp := make([]T, len(a))
	var c0, c1, c2 [1024]int32

	for _, v := range a {
		c0[(v>>lo)&1023]++
		c1[(v>>(lo+10))&1023]++
		c2[(v>>(lo+20))&1023]++
	}
	var s0, s1, s2 int32
	for i := 0; i < 1024; i++ {
		c0[i], s0 = s0, s0+c0[i]
		c1[i], s1 = s1, s1+c1[i]
		c2[i], s2 = s2, s2+c2[i]
	}

	for _, v := range a {
		b := (v >> lo) & 1023
		tmp[c0[b]] = v
		c0[b]++
	}
	for _, v := range tmp {
		b := (v >> (lo + 10)) & 1023
		a[c1[b]] = v
		c1[b]++
	}
	for _, v := range a {
		b := (v >> (lo + 20)) & 1023
		tmp[c2[b]] = v
		c2[b]++
	}

	return tmp
}

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-decorates-the-christmas-tree
// KoderunDecoratesTheChristmasTree - problem 1
func KoderunDecoratesTheChristmasTree() {
	n := int(readUint())
	q := int(readUint())

	a := make([]uint32, n)
	for i := range a {
		a[i] = readUint()
	}
	a = radix30(a, 0)

	pref := make([]int64, n+1)
	for i, v := range a {
		pref[i+1] = pref[i] + int64(v)
	}

	ks := make([]uint32, q)
	keys := make([]uint64, q)
	for i := 0; i < q; i++ {
		k := readUint()
		x := readUint()
		ks[i] = k
		keys[i] = uint64(x)<<20 | uint64(i)
	}
	keys = radix30(keys, 20)

	ans := make([]int64, q)
	p := 0
	for _, key := range keys {
		x := uint32(key >> 20)
		id := key & (1<<20 - 1)
		k := int(ks[id])

		for p < n && a[p] <= x {
			p++
		}
		if p < k {
			ans[id] = -1
		} else {
			ans[id] = int64(k)*int64(x) - (pref[p] - pref[p-k])
		}
	}

	out := make([]byte, 0, 1<<16)
	for _, v := range ans {
		out = strconv.AppendInt(out, v, 10)
		out = append(out, '\n')
		if len(out) > (1<<16)-32 {
			os.Stdout.Write(out)
			out = out[:0]
		}
	}
	os.Stdout.Write(out)
}
