package winter2026

import (
	"bufio"
	"os"
	"sort"
	"strconv"
)

const maxN = 450000

var (
	nx           [maxN][10]int32
	par, rem, id [maxN]int32
	mask         [maxN]uint16
	dig          [maxN]byte
	cnt          int32 = 1
	g            [22 * 22]int
	got          [2500]bool
	res          []int
	ends         []int32
)

func build() {
	a, b := []byte{1}, []byte{1}
	nums := [][]byte{}
	for len(b) <= 400 {
		nums = append(nums, b)
		c := make([]byte, 0, len(b)+1)
		carry := byte(0)
		for k := 0; k < len(b) || carry > 0; k++ {
			if k < len(a) {
				carry += a[k]
			}
			if k < len(b) {
				carry += b[k]
			}
			c = append(c, carry%10)
			carry /= 10
		}
		a, b = b, c
	}

	cur := make([]int32, len(nums))
	for depth := 0; depth < 400; depth++ {
		for i, s := range nums {
			if depth >= len(s) {
				continue
			}
			v, d := cur[i], s[len(s)-1-depth]
			if nx[v][d] == 0 {
				par[cnt] = v
				dig[cnt] = d
				nx[v][d] = cnt
				mask[v] |= 1 << d
				cnt++
			}
			v = nx[v][d]
			rem[v]++
			cur[i] = v
			if depth == len(s)-1 {
				id[v] = int32(i + 1)
			}
		}
	}
}

func update(v, delta int32) {
	for u := v; u != 0; u = par[u] {
		rem[u] += delta
		if rem[u] > 0 {
			mask[par[u]] |= 1 << dig[u]
		} else {
			mask[par[u]] &^= 1 << dig[u]
		}
	}
}

func dfs(p int, v int32) {
	if i := id[v]; i != 0 && !got[i] {
		got[i] = true
		res = append(res, int(i))
		ends = append(ends, v)
		update(v, -1)
	}
	if mask[v] == 0 {
		return
	}
	d := g[p]
	g[p] = 10
	for _, q := range [4]int{p - 1, p + 1, p - 22, p + 22} {
		x := g[q]
		if mask[v]>>x&1 != 0 {
			dfs(q, nx[v][x])
		}
	}
	g[p] = d
}

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-and-snow-classics
// KoderunAndSnowClassics - problem 5
func KoderunAndSnowClassics() {
	reader := bufio.NewScanner(os.Stdin)
	reader.Split(bufio.ScanWords)
	writer := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer writer.Flush()

	next := func() string {
		reader.Scan()
		return reader.Text()
	}

	build()
	t, _ := strconv.Atoi(next())
	for ; t > 0; t-- {
		n, _ := strconv.Atoi(next())
		for i := range g {
			g[i] = 10
		}
		for r := 1; r <= n; r++ {
			s := next()
			for c := 1; c <= n; c++ {
				g[r*22+c] = int(s[c-1] - '0')
			}
		}
		for r := 1; r <= n; r++ {
			for c := 1; c <= n; c++ {
				p := r*22 + c
				if mask[0]>>g[p]&1 != 0 {
					dfs(p, nx[0][g[p]])
				}
			}
		}
		sort.Ints(res)
		writer.WriteString(strconv.Itoa(len(res)))
		for _, i := range res {
			writer.WriteByte(' ')
			writer.WriteString(strconv.Itoa(i))
		}
		writer.WriteByte('\n')

		for _, v := range ends {
			update(v, 1)
		}
		for _, i := range res {
			got[i] = false
		}
		res = res[:0]
		ends = ends[:0]
	}
}
