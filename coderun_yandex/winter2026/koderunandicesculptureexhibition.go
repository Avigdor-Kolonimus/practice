package winter2026

import (
	"os"
	"strconv"
)

func rb() byte {
	if bp == bl {
		bl, _ = os.Stdin.Read(buf[:])
		bp = 0
		if bl <= 0 {
			return 0
		}
	}
	c := buf[bp]
	bp++
	return c
}

func skipToken() {
	c := rb()
	for c == ' ' || c == '\n' || c == '\r' || c == '\t' {
		c = rb()
	}
	for c > ' ' {
		c = rb()
	}
}

func readInt() uint64 {
	c := rb()
	for c < '0' {
		c = rb()
	}
	var v uint64
	for c >= '0' {
		v = v*10 + uint64(c-'0')
		c = rb()
	}
	return v
}

type item struct {
	v uint64
	l uint32
}

func radix(a, tmp []item) {
	var c1, c2 [1 << 15]int32
	for _, it := range a {
		c1[it.l&32767]++
		c2[it.l>>15]++
	}
	var s1, s2 int32
	for i := 0; i < 1<<15; i++ {
		t := c1[i]
		c1[i] = s1
		s1 += t
		t = c2[i]
		c2[i] = s2
		s2 += t
	}
	for _, it := range a {
		d := it.l & 32767
		tmp[c1[d]] = it
		c1[d]++
	}
	for _, it := range tmp {
		d := it.l >> 15
		a[c2[d]] = it
		c2[d]++
	}
}

type heap []uint64

func (h *heap) push(v uint64) {
	a := append(*h, v)
	i := len(a) - 1
	for i > 0 {
		p := (i - 1) >> 1
		if a[p] >= v {
			break
		}
		a[i] = a[p]
		i = p
	}
	a[i] = v
	*h = a
}

func (h *heap) pop() {
	a := *h
	n := len(a) - 1
	v := a[n]
	a = a[:n]
	*h = a
	if n == 0 {
		return
	}
	i := 0
	for {
		c := 2*i + 1
		if c >= n {
			break
		}
		if c+1 < n && a[c+1] > a[c] {
			c++
		}
		if a[c] <= v {
			break
		}
		a[i] = a[c]
		i = c
	}
	a[i] = v
}

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-and-ice-sculpture-exhibition
// KoderunAndIceSculptureExhibition - problem 2
func KoderunAndIceSculptureExhibition() {
	n := int(readInt())
	a := make([]item, n)
	for i := 0; i < n; i++ {
		skipToken()
		l := readInt()
		r := readInt()
		h := readInt()
		a[i] = item{v: h<<30 | r, l: uint32(l)}
	}
	{
		tmp := make([]item, n)
		radix(a, tmp)
	}

	const mask = 1<<30 - 1
	hp := make(heap, 0, 1<<16)
	ans := make([]uint64, 0, 1024)
	var cur uint64
	i := 0

	for i < n || len(hp) > 0 {
		var x uint64
		if len(hp) == 0 {
			x = uint64(a[i].l)
		} else {
			x = hp[0] & mask
			if i < n && uint64(a[i].l) < x {
				x = uint64(a[i].l)
			}
		}
		for i < n && uint64(a[i].l) == x {
			hp.push(a[i].v)
			i++
		}
		for len(hp) > 0 && hp[0]&mask <= x {
			hp.pop()
		}
		var nh uint64
		if len(hp) > 0 {
			nh = hp[0] >> 30
		}
		if nh != cur {
			ans = append(ans, x<<30|nh)
			cur = nh
		}
	}

	out := make([]byte, 0, 1<<16)
	out = strconv.AppendInt(out, int64(len(ans)), 10)
	out = append(out, '\n')
	for _, p := range ans {
		out = strconv.AppendUint(out, p>>30, 10)
		out = append(out, ' ')
		out = strconv.AppendUint(out, p&mask, 10)
		out = append(out, '\n')
		if len(out) > 1<<16-64 {
			os.Stdout.Write(out)
			out = out[:0]
		}
	}
	os.Stdout.Write(out)
}
