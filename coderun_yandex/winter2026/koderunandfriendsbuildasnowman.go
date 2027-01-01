package winter2026

import (
	"bufio"
	"math/bits"
	"os"
	"slices"
	"strconv"
)

type fastScanner2 struct {
	r *bufio.Reader
}

func newFastScanner2() *fastScanner2 {
	return &fastScanner2{r: bufio.NewReaderSize(os.Stdin, 1<<20)}
}

func (fs *fastScanner2) nextInt() int {
	r := fs.r
	b, err := r.ReadByte()
	for err == nil && (b <= ' ') {
		b, err = r.ReadByte()
	}
	if err != nil {
		return 0
	}
	sign := 1
	if b == '-' {
		sign = -1
		b, err = r.ReadByte()
	}
	val := 0
	for err == nil && b >= '0' && b <= '9' {
		val = val*10 + int(b-'0')
		b, err = r.ReadByte()
	}
	return val * sign
}

type dsu struct {
	p, sz, nxt []int
}

func newDSU(n int) *dsu {
	p := make([]int, n)
	sz := make([]int, n)
	nxt := make([]int, n)
	for i := 0; i < n; i++ {
		p[i] = i
		sz[i] = 1
		nxt[i] = i
	}
	return &dsu{p: p, sz: sz, nxt: nxt}
}

func (d *dsu) find(x int) int {
	p := d.p
	for p[x] != x {
		p[x] = p[p[x]]
		x = p[x]
	}
	return x
}

func (d *dsu) unite(a, b int) int {
	a = d.find(a)
	b = d.find(b)
	if a == b {
		return a
	}
	if d.sz[a] < d.sz[b] {
		a, b = b, a
	}
	d.p[b] = a
	d.sz[a] += d.sz[b]
	d.nxt[a], d.nxt[b] = d.nxt[b], d.nxt[a]
	return a
}

type edgeTM struct {
	a, b, t int
}

type csrGraph struct {
	n    int
	head []int
	to   []int
	tm   []int
}

func newCSRGraph(n int, edges []edgeTM) csrGraph {
	head := make([]int, n+1)
	for _, e := range edges {
		head[e.a+1]++
	}
	for i := 0; i < n; i++ {
		head[i+1] += head[i]
	}
	pos := make([]int, n+1)
	copy(pos, head)
	to := make([]int, len(edges))
	tm := make([]int, len(edges))
	for _, e := range edges {
		idx := pos[e.a]
		to[idx] = e.b
		tm[idx] = e.t
		pos[e.a] = idx + 1
	}
	return csrGraph{n: n, head: head, to: to, tm: tm}
}

func sat2(g, gr *csrGraph, lim int) bool {
	N := g.n
	order := make([]int, 0, N)
	comp := make([]int, N)
	for i := range comp {
		comp[i] = -1
	}
	used := make([]byte, N)

	var dfs1 func(v int)
	dfs1 = func(v int) {
		used[v] = 1
		for i := g.head[v]; i < g.head[v+1]; i++ {
			if g.tm[i] <= lim {
				u := g.to[i]
				if used[u] == 0 {
					dfs1(u)
				}
			}
		}
		order = append(order, v)
	}

	var dfs2 func(v, c int)
	dfs2 = func(v, c int) {
		comp[v] = c
		for i := gr.head[v]; i < gr.head[v+1]; i++ {
			if gr.tm[i] <= lim {
				u := gr.to[i]
				if comp[u] == -1 {
					dfs2(u, c)
				}
			}
		}
	}

	for v := 0; v < N; v++ {
		if used[v] == 0 {
			dfs1(v)
		}
	}
	c := 0
	for i := N - 1; i >= 0; i-- {
		v := order[i]
		if comp[v] == -1 {
			dfs2(v, c)
			c++
		}
	}
	for v := 0; v < N; v += 2 {
		if comp[v] == comp[v+1] {
			return false
		}
	}
	return true
}

type pqItem struct {
	val int
	c   int
}

type maxPQ []pqItem

func (h *maxPQ) push(x pqItem) {
	a := *h
	a = append(a, x)
	i := len(a) - 1
	for i > 0 {
		p := (i - 1) >> 1
		if a[p].val >= a[i].val {
			break
		}
		a[p], a[i] = a[i], a[p]
		i = p
	}
	*h = a
}

func (h *maxPQ) pop() pqItem {
	a := *h
	top := a[0]
	last := a[len(a)-1]
	a = a[:len(a)-1]
	if len(a) > 0 {
		a[0] = last
		i := 0
		n := len(a)
		for {
			l := i<<1 + 1
			r := l + 1
			best := i
			if l < n && a[l].val > a[best].val {
				best = l
			}
			if r < n && a[r].val > a[best].val {
				best = r
			}
			if best == i {
				break
			}
			a[i], a[best] = a[best], a[i]
			i = best
		}
	}
	*h = a
	return top
}

type pairIJ struct {
	first, second int
}

const blockW = 1024

func solve(fs *fastScanner2, w *bufio.Writer) {
	n := fs.nextInt()
	m := fs.nextInt()
	q := fs.nextInt()
	k := fs.nextInt()

	where := make([][]int, m+1)
	for i := range n {
		c := fs.nextInt()
		for range c {
			x := fs.nextInt()
			where[x] = append(where[x], i)
		}
	}

	req := make([]pairIJ, q)
	for i := range q {
		a := fs.nextInt() - 1
		b := fs.nextInt() - 1
		req[i] = pairIJ{a, b}
	}

	nid := make([]int, n)
	for i := range nid {
		nid[i] = -1
	}
	cnt := 0
	for i := range q {
		if nid[req[i].first] == -1 {
			nid[req[i].first] = cnt
			cnt++
		}
		req[i].first = nid[req[i].first]
		if nid[req[i].second] == -1 {
			nid[req[i].second] = cnt
			cnt++
		}
		req[i].second = nid[req[i].second]
	}
	for i := range n {
		if nid[i] == -1 {
			nid[i] = cnt
			cnt++
		}
	}
	for i := range where {
		for j := range where[i] {
			where[i][j] = nid[where[i][j]]
		}
	}

	tu := make([]int, n)
	for i := range tu {
		tu[i] = q + 1
	}
	for i := q - 1; i >= 0; i-- {
		tu[req[i].first] = i + 1
		tu[req[i].second] = i + 1
	}

	adj := make([][]int, 2*n)
	var units []int
	rel := make([]byte, n)
	never := false
	for v := 0; v < k; v++ {
		wv := where[v]
		if len(wv) == 0 {
			never = true
		} else if len(wv) == 1 {
			u := wv[0]
			units = append(units, 2*u)
			rel[u] = 1
		} else {
			a, b := wv[0], wv[1]
			adj[2*a+1] = append(adj[2*a+1], 2*b)
			adj[2*b+1] = append(adj[2*b+1], 2*a)
			rel[a] = 1
			rel[b] = 1
		}
	}
	for _, s := range where[k] {
		units = append(units, 2*s+1)
	}
	for i := range adj {
		slices.Sort(adj[i])
	}

	var answ []int
	if !never {
		edges := make([]edgeTM, 0, 2*n+len(units)+4*q)
		for v := 0; v < 2*n; v++ {
			for _, u := range adj[v] {
				edges = append(edges, edgeTM{v, u, 0})
			}
		}
		for _, l := range units {
			edges = append(edges, edgeTM{l ^ 1, l, 0})
		}
		for i := range q {
			a, b := req[i].first, req[i].second
			t := i + 1
			edges = append(edges,
				edgeTM{2 * a, 2*b + 1, t},
				edgeTM{2*b + 1, 2 * a, t},
				edgeTM{2*a + 1, 2 * b, t},
				edgeTM{2 * b, 2*a + 1, t},
			)
		}
		edgesRev := make([]edgeTM, len(edges))
		for i, e := range edges {
			edgesRev[i] = edgeTM{e.b, e.a, e.t}
		}
		g := newCSRGraph(2*n, edges)
		gr := newCSRGraph(2*n, edgesRev)

		tx := q + 1
		par := newDSU(2 * n)
		for i := 0; i < q && tx == q+1; i++ {
			a, b := req[i].first, req[i].second
			par.unite(2*a, 2*b+1)
			par.unite(2*a+1, 2*b)
			if par.find(2*a) == par.find(2*a+1) {
				tx = i + 1
			}
		}

		low, high := 0, tx
		if sat2(&g, &gr, tx-1) {
			low = tx - 1
		} else {
			for high-low > 1 {
				mid := (low + high) / 2
				if sat2(&g, &gr, mid) {
					low = mid
				} else {
					high = mid
				}
			}
		}
		last := low

		d := newDSU(2 * n)
		D := make([]int, 2*n)
		sent := make([]int, 2*n)
		proc := make([]int, 2*n)
		M := 0
		done := 0
		var pq maxPQ

		raise := func(c, val int) {
			if D[c] >= val || val <= done {
				return
			}
			D[c] = val
			pq.push(pqItem{val: val, c: c})
			other := D[d.find(c^1)]
			mn := val
			if other < mn {
				mn = other
			}
			if mn > M {
				M = mn
			}
		}

		flush := func() {
			for len(pq) > 0 {
				top := pq.pop()
				val, c0 := top.val, top.c
				c := d.find(c0)
				if D[c] != val || proc[c] >= val {
					continue
				}
				proc[c] = val
				x := c
				for {
					if sent[x] < val {
						sent[x] = val
						for _, y := range adj[x] {
							raise(d.find(y), val)
						}
					}
					x = d.nxt[x]
					if x == c {
						break
					}
				}
			}
		}

		for _, l := range units {
			raise(l, q+1)
		}
		for u := 0; u < n; u++ {
			if rel[u] != 0 {
				raise(2*u+1, tu[u])
			}
		}
		flush()

		stamp := make([]int, 2*n)
		for i := range stamp {
			stamp[i] = -1
		}
		tin := make([]int, 2*n)
		lw := make([]int, 2*n)
		onst := make([]byte, 2*n)
		scc := make([]int, 2*n)
		tid := make([]int, 2*n)
		tst := make([]int, 2*n)
		for i := range tst {
			tst[i] = -1
		}

		ah := make([]int, 2*n+1)
		for x := 0; x < 2*n; x++ {
			ah[x+1] = ah[x] + len(adj[x])
		}
		at := make([]int, ah[2*n])
		for x := 0; x < 2*n; x++ {
			copy(at[ah[x]:ah[x+1]], adj[x])
		}

		var pool []uint64
		var vis []uint64

		blk := 0
		for L := 1; L <= last; L += blockW {
			R := L + blockW - 1
			if R > last {
				R = last
			}
			B := R - L + 1

			var term []int
			cntK := make([]int, B)
			var nadj [][]pairIJ

			getT := func(c int) int {
				if tst[c] != blk {
					tst[c] = blk
					id := len(term)
					tid[c] = id
					term = append(term, c)
					nadj = append(nadj, nil)
				}
				return tid[c]
			}

			for j := 0; j < B; j++ {
				a, b := req[L+j-1].first, req[L+j-1].second
				pairs := [2]pairIJ{{2 * a, 2*b + 1}, {2*a + 1, 2 * b}}
				for _, pr := range pairs {
					cx := d.find(pr.first)
					cy := d.find(pr.second)
					if cx == cy {
						continue
					}
					txc := getT(cx)
					tyc := getT(cy)
					nadj[txc] = append(nadj[txc], pairIJ{tyc, j})
					nadj[tyc] = append(nadj[tyc], pairIJ{txc, j})
				}
				cntK[j] = len(term)
			}

			K := len(term)
			C := 0
			col := make([]int, K)
			for i := range col {
				col[i] = -1
			}
			var colT []int
			cntC := make([]int, B)
			tIdx := 0
			for j := 0; j < B; j++ {
				for ; tIdx < cntK[j]; tIdx++ {
					if D[term[tIdx]] <= R {
						col[tIdx] = C
						C++
						colT = append(colT, tIdx)
					}
				}
				cntC[j] = C
			}

			KW := (C + 63) / 64

			var st []int
			var rlo, rhi, mark, sl, slStart []int
			var off []int
			pool = make([]uint64, KW)
			timer, numScc := 0, 0

			var dfs func(c int)
			dfs = func(c int) {
				stamp[c] = blk
				tin[c] = timer
				lw[c] = timer
				timer++
				st = append(st, c)
				onst[c] = 1
				slStart = append(slStart, len(sl))

				x := c
				for {
					for i := ah[x]; i < ah[x+1]; i++ {
						t := d.find(at[i])
						if D[t] > R {
							continue
						}
						if stamp[t] != blk {
							dfs(t)
						}
						if onst[t] != 0 {
							cand := lw[t]
							if tin[t] < tin[c] {
								cand = tin[t]
							}
							if cand < lw[c] {
								lw[c] = cand
							}
						} else {
							sl = append(sl, scc[t])
						}
					}
					x = d.nxt[x]
					if x == c {
						break
					}
				}

				from := slStart[len(slStart)-1]
				slStart = slStart[:len(slStart)-1]
				if lw[c] != tin[c] {
					return
				}

				lo, hi := KW, -1
				var own []int
				mark = append(mark, -1)
				for {
					t := st[len(st)-1]
					st = st[:len(st)-1]
					onst[t] = 0
					scc[t] = numScc
					if tst[t] == blk {
						b := col[tid[t]]
						own = append(own, b)
						wIdx := b / 64
						if wIdx < lo {
							lo = wIdx
						}
						if wIdx > hi {
							hi = wIdx
						}
					}
					if t == c {
						break
					}
				}

				sz := 0
				for i := from; i < len(sl); i++ {
					s := sl[i]
					if rlo[s] > rhi[s] || mark[s] == numScc {
						continue
					}
					mark[s] = numScc
					sl[from+sz] = s
					sz++
					if rlo[s] < lo {
						lo = rlo[s]
					}
					if rhi[s] > hi {
						hi = rhi[s]
					}
				}

				minLo := lo
				if KW < minLo {
					minLo = KW
				}
				off = append(off, len(pool)-minLo)
				rlo = append(rlo, lo)
				rhi = append(rhi, hi)

				if lo <= hi {
					base := len(pool)
					pool = append(pool, make([]uint64, hi-lo+1)...)
					bs := pool[base-lo:]
					for _, b := range own {
						bs[b/64] |= uint64(1) << (uint(b) % 64)
					}
					for i := from; i < from+sz; i++ {
						s := sl[i]
						bt := pool[off[s]:]
						for wIdx := rlo[s]; wIdx <= rhi[s]; wIdx++ {
							bs[wIdx] |= bt[wIdx]
						}
					}
				}
				sl = sl[:from]
				numScc++
			}

			for _, c := range term {
				if D[c] <= R && stamp[c] != blk {
					dfs(c)
				}
			}

			vis = make([]uint64, KW)
			var qu []int
			for j := 0; j < B; j++ {
				v := L + j
				kj := cntK[j]
				kc := cntC[j]
				isBad := M > v
				visWords := (kc + 63) / 64
				clear(vis[:visWords])
				qu = qu[:0]

				seen := func(t int) bool {
					ct := col[t]
					return ct == -1 || ((vis[ct/64]>>(uint(ct)%64))&1) != 0
				}

				for t := 0; t < kj && !isBad; t++ {
					if D[term[t]] > v {
						ct := col[t]
						if ct != -1 {
							vis[ct/64] |= uint64(1) << (uint(ct) % 64)
						}
						qu = append(qu, 2*t)
					}
				}

				for h := 0; h < len(qu) && !isBad; h++ {
					qh := qu[h]
					u := qh / 2
					c := term[u]
					for _, ed := range nadj[u] {
						if ed.second > j {
							break
						}
						t := ed.first
						if !seen(t) {
							ct := col[t]
							vis[ct/64] |= uint64(1) << (uint(ct) % 64)
							qu = append(qu, 2*t+1)
						}
					}
					if D[c] > v || (qh&1) == 0 {
						continue
					}
					if D[d.find(c^1)] > v {
						isBad = true
						break
					}
					s := scc[c]
					hi := rhi[s]
					maxW := (kc - 1) / 64
					if maxW < hi {
						hi = maxW
					}
					row := pool[off[s]:]
					for wIdx := rlo[s]; wIdx <= hi; wIdx++ {
						nw := row[wIdx] & ^vis[wIdx]
						if wIdx == (kc-1)/64 && (kc%64) != 0 {
							nw &= (uint64(1) << (uint(kc) % 64)) - 1
						}
						vis[wIdx] |= nw
						for nw != 0 {
							bit := bits.TrailingZeros64(nw)
							qu = append(qu, 2*colT[wIdx*64+bit])
							nw &= nw - 1
						}
					}
				}

				if !isBad {
					answ = append(answ, v)
				}
			}

			for v := L; v <= R; v++ {
				a, b := req[v-1].first, req[v-1].second
				pairs := [2]pairIJ{{2 * a, 2*b + 1}, {2*a + 1, 2 * b}}
				for _, pr := range pairs {
					cx := d.find(pr.first)
					cy := d.find(pr.second)
					if cx == cy {
						continue
					}
					val := D[cx]
					if D[cy] > val {
						val = D[cy]
					}
					prMin := proc[cx]
					if proc[cy] < prMin {
						prMin = proc[cy]
					}
					r := d.unite(cx, cy)
					D[r] = val
					proc[r] = prMin
					if val > done {
						other := D[d.find(r^1)]
						mn := min(val, other)
						M = max(M, mn)
						pq.push(pqItem{val: val, c: r})
					}
				}
			}
			done = R
			flush()
			blk++
		}
	}

	w.WriteString(strconv.Itoa(len(answ)))
	w.WriteByte('\n')
	for i, x := range answ {
		if i > 0 {
			w.WriteByte(' ')
		}
		w.WriteString(strconv.Itoa(x))
	}
	w.WriteByte('\n')
}

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-and-friends-build-a-snowman
// KoderunAndFriendsBuildASnowman - problem 8
func KoderunAndFriendsBuildASnowman() {
	fs := newFastScanner2()
	w := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer w.Flush()

	testCount := fs.nextInt()
	for range testCount {
		solve(fs, w)
	}
}
