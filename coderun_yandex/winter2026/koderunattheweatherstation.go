package winter2026

import (
	"bufio"
	"os"
	"strconv"
)

type FastScanner struct {
	r   *os.File
	buf []byte
	pos int
	n   int
}

func NewFastScanner() *FastScanner {
	return &FastScanner{
		r:   os.Stdin,
		buf: make([]byte, 1<<20),
	}
}

func (s *FastScanner) readByte() byte {
	if s.pos >= s.n {
		s.n, _ = s.r.Read(s.buf)
		s.pos = 0
		if s.n == 0 {
			return 0
		}
	}
	b := s.buf[s.pos]
	s.pos++
	return b
}

func (s *FastScanner) NextInt() int {
	c := s.readByte()
	for c <= ' ' {
		c = s.readByte()
	}

	x := 0
	for c >= '0' && c <= '9' {
		x = x*10 + int(c-'0')
		c = s.readByte()
	}
	return x
}

func (s *FastScanner) NextWord() string {
	c := s.readByte()
	for c <= ' ' {
		c = s.readByte()
	}

	word := make([]byte, 0, 10)
	for c > ' ' {
		word = append(word, c)
		c = s.readByte()
	}
	return string(word)
}

type FastWriter struct {
	w   *bufio.Writer
	buf []byte
}

func NewFastWriter() *FastWriter {
	return &FastWriter{
		w:   bufio.NewWriterSize(os.Stdout, 1<<20),
		buf: make([]byte, 0, 32),
	}
}

func (w *FastWriter) Int(x int) {
	w.buf = strconv.AppendInt(w.buf[:0], int64(x), 10)
	w.w.Write(w.buf)
}

func (w *FastWriter) Byte(c byte) {
	w.w.WriteByte(c)
}

func (w *FastWriter) Flush() {
	w.w.Flush()
}

const (
	Bridge uint8 = iota
	CycleStart
	CycleNext
)

const (
	White uint8 = iota
	Gray
	Black
)

type CactusCoder struct {
	offset   []int
	adjacent []int

	parent []int
	degree []int

	path     []int
	nextEdge []int

	state []uint8
	label []uint8
}

func NewCactusCoder() *CactusCoder {
	return &CactusCoder{}
}

func tritsPerNumber(n int) int {
	trits := 0
	for power := int64(3); power <= int64(n); power *= 3 {
		trits++
	}
	return trits
}

func (c *CactusCoder) buildAdjacency(n int, edges [][2]int) {
	c.offset = make([]int, n+2)

	for _, e := range edges {
		u, v := e[0], e[1]
		c.offset[u+1]++
		c.offset[v+1]++
	}

	for v := 1; v <= n+1; v++ {
		c.offset[v] += c.offset[v-1]
	}

	fill := make([]int, n+1)
	copy(fill, c.offset[:n+1])

	c.adjacent = make([]int, 2*len(edges))

	for _, e := range edges {
		u, v := e[0], e[1]

		c.adjacent[fill[u]] = v
		fill[u]++

		c.adjacent[fill[v]] = u
		fill[v]++
	}
}

func (c *CactusCoder) openVertex(v, from int) {
	c.state[v] = Gray
	c.parent[v] = from

	c.path = append(c.path, v)
	c.nextEdge = append(c.nextEdge, c.offset[v])
}

func (c *CactusCoder) markCycleUpTo(top int) {
	i := len(c.path) - 1

	for c.path[i-1] != top {
		c.label[c.path[i]] = CycleNext
		i--
	}

	c.label[c.path[i]] = CycleStart
}

func (c *CactusCoder) markCycles(n int) {
	c.state = make([]uint8, n+1)
	c.label = make([]uint8, n+1)
	c.parent = make([]int, n+1)

	c.path = make([]int, 0, n)
	c.nextEdge = make([]int, 0, n)
	c.openVertex(n, 0)

	for len(c.path) > 0 {
		last := len(c.path) - 1

		v := c.path[last]
		edge := c.nextEdge[last]

		if edge == c.offset[v+1] {
			c.state[v] = Black
			c.path = c.path[:last]
			c.nextEdge = c.nextEdge[:last]
			continue
		}

		c.nextEdge[last]++

		to := c.adjacent[edge]

		if c.state[to] == White {
			c.openVertex(to, v)
		} else if c.state[to] == Gray && to != c.parent[v] {
			c.markCycleUpTo(to)
		}
	}
}

func (c *CactusCoder) appendPrufer(n int, code *[]int) {
	c.degree = make([]int, n+1)

	for v := 1; v < n; v++ {
		c.degree[v] = 1
	}
	c.degree[n] = 0

	for v := 1; v < n; v++ {
		c.degree[c.parent[v]]++
	}

	pointer := 1

	for c.degree[pointer] != 1 {
		pointer++
	}

	leaf := pointer

	for i := 0; i < n-2; i++ {
		next := c.parent[leaf]
		*code = append(*code, next)

		c.degree[next]--

		if c.degree[next] == 1 && next < pointer {
			leaf = next
		} else {
			for {
				pointer++
				if c.degree[pointer] == 1 {
					break
				}
			}
			leaf = pointer
		}
	}
}

func (c *CactusCoder) appendLabels(n int, code *[]int) {
	trits := tritsPerNumber(n)

	for low := 1; low < n; low += trits {
		high := low + trits - 1
		if high >= n {
			high = n - 1
		}

		value := 0

		for v := high; v >= low; v-- {
			value = value*3 + int(c.label[v])
		}

		*code = append(*code, value+1)
	}
}

func (c *CactusCoder) Encode(n int, edges [][2]int) []int {
	code := make([]int, 0)

	code = append(code, n)

	if n <= 2 {
		return code
	}

	c.buildAdjacency(n, edges)
	c.markCycles(n)
	c.appendPrufer(n, &code)
	c.appendLabels(n, &code)

	return code
}

func (c *CactusCoder) restoreParents(n int, code []int) {
	c.degree = make([]int, n+1)

	for v := 1; v <= n; v++ {
		c.degree[v] = 1
	}

	for i := 1; i <= n-2; i++ {
		c.degree[code[i]]++
	}

	c.parent = make([]int, n+1)

	pointer := 1

	for c.degree[pointer] != 1 {
		pointer++
	}

	leaf := pointer

	for i := 1; i <= n-2; i++ {
		next := code[i]

		c.parent[leaf] = next
		c.degree[next]--

		if c.degree[next] == 1 && next < pointer {
			leaf = next
		} else {
			for {
				pointer++
				if c.degree[pointer] == 1 {
					break
				}
			}
			leaf = pointer
		}
	}

	c.parent[leaf] = n
}

func (c *CactusCoder) restoreLabels(n int, code []int) {
	c.label = make([]uint8, n+1)

	trits := tritsPerNumber(n)
	index := n - 1

	for low := 1; low < n; low += trits {
		high := low + trits - 1
		if high >= n {
			high = n - 1
		}

		value := code[index] - 1
		index++

		for v := low; v <= high; v++ {
			c.label[v] = uint8(value % 3)
			value /= 3
		}
	}
}

func (c *CactusCoder) restoreEdges(n int) [][2]int {
	next := make([]int, n+1)
	edges := make([][2]int, 0, n+n/2)
	for v := 1; v < n; v++ {
		edges = append(edges, [2]int{
			v,
			c.parent[v],
		})

		if c.label[v] == CycleNext {
			next[c.parent[v]] = v
		}
	}

	for v := 1; v < n; v++ {
		if c.label[v] != CycleStart {
			continue
		}

		bottom := v

		for next[bottom] != 0 {
			bottom = next[bottom]
		}

		edges = append(edges, [2]int{
			bottom,
			c.parent[v],
		})
	}

	return edges
}

func (c *CactusCoder) Decode(code []int) [][2]int {
	n := code[0]

	if n == 1 {
		return nil
	}

	if n == 2 {
		return [][2]int{{1, 2}}
	}

	c.restoreParents(n, code)
	c.restoreLabels(n, code)

	return c.restoreEdges(n)
}

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-at-the-weather-station
// KoderunAtTheWeatherStation - problem 6
func KoderunAtTheWeatherStation() {
	in := NewFastScanner()
	out := NewFastWriter()
	defer out.Flush()

	mode := in.NextWord()
	t := in.NextInt()

	coder := NewCactusCoder()

	for test := 0; test < t; test++ {
		if mode == "encode" {
			n := in.NextInt()
			m := in.NextInt()

			edges := make([][2]int, m)

			for i := 0; i < m; i++ {
				edges[i][0] = in.NextInt()
				edges[i][1] = in.NextInt()
			}

			code := coder.Encode(n, edges)

			out.Int(len(code))
			out.Byte('\n')

			for i, x := range code {
				if i > 0 {
					out.Byte(' ')
				}
				out.Int(x)
			}
			out.Byte('\n')

		} else {
			k := in.NextInt()

			code := make([]int, k)

			for i := 0; i < k; i++ {
				code[i] = in.NextInt()
			}

			edges := coder.Decode(code)

			n := code[0]
			out.Int(n)
			out.Byte(' ')
			out.Int(len(edges))
			out.Byte('\n')

			for _, e := range edges {
				out.Int(e[0])
				out.Byte(' ')
				out.Int(e[1])
				out.Byte('\n')
			}
		}
	}
}
