package winter2026

import (
	"bufio"
	"io"
	"os"
)

var data []byte
var pos int

func next() []byte {
	for pos < len(data) && data[pos] <= ' ' {
		pos++
	}
	start := pos
	for pos < len(data) && data[pos] > ' ' {
		pos++
	}
	return data[start:pos]
}

func nextInt() int {
	x := 0
	for _, c := range next() {
		x = x*10 + int(c-'0')
	}
	return x
}

const W = 32
const B = W * 64

type Row [W]uint64
type Item struct{ c, bit, id int32 }

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-and-the-winter-festival
// KoderunAndTheWinterFestival - problem 4
func KoderunAndTheWinterFestival() {
	data, _ = io.ReadAll(os.Stdin)
	n, m, q := nextInt(), nextInt(), nextInt()

	site := make(map[string]int32, m)
	for i := range m {
		site[string(next())] = int32(i)
	}
	typ := make(map[string]int32, n)
	getType := func(s []byte) int32 {
		if id, ok := typ[string(s)]; ok {
			return id
		}
		id := int32(len(typ))
		typ[string(s)] = id
		return id
	}

	L, R := make([]int32, n), make([]int32, n)
	E := make([]int32, 0, 3200000)
	direct := make([]Item, 0, 200000)
	for range n {
		a := getType(next())
		L[a] = int32(len(E))
		for k := nextInt(); k > 0; k-- {
			E = append(E, getType(next()))
		}
		R[a] = int32(len(E))
		for p := nextInt(); p > 0; p-- {
			direct = append(direct, Item{c: a, bit: site[string(next())]})
		}
	}

	tin, low, comp := make([]int32, n), make([]int32, n), make([]int32, n)
	it := append([]int32(nil), L...)
	st := make([]int32, 0, n)
	call := make([]int32, 0, n)
	order := make([]int32, 0, n)
	first := make([]int, 0, n+1)
	for i := range comp {
		comp[i] = -1
	}

	timer, C := int32(0), int32(0)
	enter := func(v int32) {
		timer++
		tin[v], low[v] = timer, timer
		st = append(st, v)
		call = append(call, v)
	}
	for root := range n {
		if tin[root] != 0 {
			continue
		}
		enter(int32(root))
		for len(call) > 0 {
			v := call[len(call)-1]
			if it[v] < R[v] {
				u := E[it[v]]
				it[v]++
				if tin[u] == 0 {
					enter(u)
				} else if comp[u] < 0 {
					low[v] = min(low[v], tin[u])
				}
				continue
			}
			call = call[:len(call)-1]
			if len(call) > 0 {
				par := call[len(call)-1]
				low[par] = min(low[par], low[v])
			}
			if low[v] == tin[v] {
				first = append(first, len(order))
				for {
					u := st[len(st)-1]
					st = st[:len(st)-1]
					comp[u] = C
					order = append(order, u)
					if u == v {
						break
					}
				}
				C++
			}
		}
	}
	first = append(first, n)

	head := make([]int, C+1)
	G := make([]int32, 0, len(E))
	last := make([]int32, C)
	for c := int32(0); c < C; c++ {
		head[c] = len(G)
		for _, v := range order[first[c]:first[c+1]] {
			for _, u := range E[L[v]:R[v]] {
				d := comp[u]
				if d != c && last[d] != c+1 {
					last[d] = c + 1
					G = append(G, d)
				}
			}
		}
	}
	head[C] = len(G)

	blocks := (m + B - 1) / B
	own := make([][]Item, blocks)
	for _, x := range direct {
		b := x.bit / B
		own[b] = append(own[b], Item{c: comp[x.c], bit: x.bit % B})
	}
	qs := make([][]Item, blocks)
	ans := make([]byte, q)
	for i := range q {
		a, okA := typ[string(next())]
		s, okS := site[string(next())]
		if !okA || !okS {
			ans[i] = 2
			continue
		}
		qs[s/B] = append(qs[s/B], Item{comp[a], s % B, int32(i)})
	}

	rows := make([]Row, C)
	for b := range blocks {
		if len(qs[b]) == 0 {
			continue
		}
		clear(rows)
		for _, x := range own[b] {
			rows[x.c][x.bit/64] |= 1 << (x.bit % 64)
		}
		for c := 0; c < int(C); c++ {
			to := &rows[c]
			for _, d := range G[head[c]:head[c+1]] {
				from := &rows[d]
				for w := 0; w < W; w += 4 {
					to[w] |= from[w]
					to[w+1] |= from[w+1]
					to[w+2] |= from[w+2]
					to[w+3] |= from[w+3]
				}
			}
		}
		for _, x := range qs[b] {
			ans[x.id] = byte(rows[x.c][x.bit/64] >> (x.bit % 64) & 1)
		}
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	words := [3]string{"NO\n", "YES\n", "ERROR\n"}
	for _, x := range ans {
		out.WriteString(words[x])
	}
}
