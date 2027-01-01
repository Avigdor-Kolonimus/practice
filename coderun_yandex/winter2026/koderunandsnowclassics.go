package winter2026

import (
	"bufio"
	"math/bits"
	"os"
	"strconv"
)

const (
	maxSide    = 20
	maxCells   = maxSide * maxSide
	stride     = maxSide + 1
	boardSlots = stride * maxSide
	wordsCount = 7 // 7 * 64 = 448 >= 420
	lastMask   = uint64(1)<<(boardSlots%64) - 1
	cacheCap   = 1 << 17 // 131072
)

type bitset [wordsCount]uint64

func (b *bitset) set(idx int) {
	b[idx>>6] |= 1 << (uint(idx) & 63)
}

func (b bitset) test(idx int) bool {
	return (b[idx>>6] & (1 << (uint(idx) & 63))) != 0
}

func (b bitset) any() bool {
	return (b[0] | b[1] | b[2] | b[3] | b[4] | b[5] | b[6]) != 0
}

func (b bitset) none() bool {
	return (b[0] | b[1] | b[2] | b[3] | b[4] | b[5] | b[6]) == 0
}

func (b bitset) count() int {
	return bits.OnesCount64(b[0]) + bits.OnesCount64(b[1]) + bits.OnesCount64(b[2]) +
		bits.OnesCount64(b[3]) + bits.OnesCount64(b[4]) + bits.OnesCount64(b[5]) +
		bits.OnesCount64(b[6])
}

func (b bitset) and(o bitset) bitset {
	return bitset{
		b[0] & o[0], b[1] & o[1], b[2] & o[2], b[3] & o[3],
		b[4] & o[4], b[5] & o[5], b[6] & o[6],
	}
}

func (b bitset) or(o bitset) bitset {
	return bitset{
		b[0] | o[0], b[1] | o[1], b[2] | o[2], b[3] | o[3],
		b[4] | o[4], b[5] | o[5], b[6] | o[6],
	}
}

func (b bitset) hash() uint64 {
	var h uint64 = 14695981039346656037
	h = (h ^ b[0]) * 1099511628211
	h = (h ^ b[1]) * 1099511628211
	h = (h ^ b[2]) * 1099511628211
	h = (h ^ b[3]) * 1099511628211
	h = (h ^ b[4]) * 1099511628211
	h = (h ^ b[5]) * 1099511628211
	h = (h ^ b[6]) * 1099511628211
	return h
}

func adjacentTo(b bitset) bitset {
	var res bitset
	const s = stride
	const rs = 64 - stride

	res[0] = (b[0] << 1) | (b[0] >> 1) | (b[1] << 63) | (b[0] << s) | (b[0] >> s) | (b[1] << rs)
	res[1] = (b[1] << 1) | (b[0] >> 63) | (b[1] >> 1) | (b[2] << 63) | (b[1] << s) | (b[0] >> rs) | (b[1] >> s) | (b[2] << rs)
	res[2] = (b[2] << 1) | (b[1] >> 63) | (b[2] >> 1) | (b[3] << 63) | (b[2] << s) | (b[1] >> rs) | (b[2] >> s) | (b[3] << rs)
	res[3] = (b[3] << 1) | (b[2] >> 63) | (b[3] >> 1) | (b[4] << 63) | (b[3] << s) | (b[2] >> rs) | (b[3] >> s) | (b[4] << rs)
	res[4] = (b[4] << 1) | (b[3] >> 63) | (b[4] >> 1) | (b[5] << 63) | (b[4] << s) | (b[3] >> rs) | (b[4] >> s) | (b[5] << rs)
	res[5] = (b[5] << 1) | (b[4] >> 63) | (b[5] >> 1) | (b[6] << 63) | (b[5] << s) | (b[4] >> rs) | (b[5] >> s) | (b[6] << rs)
	res[6] = ((b[6] << 1) | (b[5] >> 63) | (b[6] >> 1) | (b[6] << s) | (b[5] >> rs) | (b[6] >> s)) & lastMask
	return res
}

type window struct {
	prefix       uint16
	lastDigitBit uint16
}

type fibNumber struct {
	digits  []byte
	windows []window
}

func addDecimal(a, b []byte) []byte {
	n := max(len(a), len(b))
	buf := make([]byte, n+1)
	i, j, k := len(a)-1, len(b)-1, n
	carry := 0
	for i >= 0 || j >= 0 || carry != 0 {
		sum := carry
		if i >= 0 {
			sum += int(a[i] - '0')
			i--
		}
		if j >= 0 {
			sum += int(b[j] - '0')
			j--
		}
		buf[k] = byte('0' + sum%10)
		carry = sum / 10
		k--
	}
	return buf[k+1:]
}

func buildFibCatalog() []fibNumber {
	var res []fibNumber
	a := []byte("1")
	b := []byte("2")
	for len(a) <= maxCells {
		var wins []window
		code := 0
		for p := 0; p < len(a); p++ {
			d := int(a[p] - '0')
			if p >= 3 {
				wins = append(wins, window{
					prefix:       uint16(code),
					lastDigitBit: uint16(1 << uint(d)),
				})
			}
			code = 10*(code%100) + d
		}
		cp := make([]byte, len(a))
		copy(cp, a)
		res = append(res, fibNumber{digits: cp, windows: wins})

		next := addDecimal(a, b)
		a, b = b, next
	}
	return res
}

type neighbors struct {
	cells [4]int
	count int
}

type failedEntry struct {
	occupied bitset
	pos      uint16
	cell     uint16
	gen      uint32
}

type pathSearch struct {
	graph  *[boardSlots]neighbors
	layers [maxCells]bitset
	future [maxCells]bitset
	length int
	endPos int

	table []failedEntry
	gen   uint32
	size  int
}

func newPathSearch() *pathSearch {
	return &pathSearch{
		table: make([]failedEntry, cacheCap),
		gen:   1,
	}
}

func (ps *pathSearch) nextGen() {
	ps.gen++
	if ps.gen == 0 {
		for i := range ps.table {
			ps.table[i].gen = 0
		}
		ps.gen = 1
	}
	ps.size = 0
}

func (ps *pathSearch) hashState(pos, cell int, occ bitset) uint32 {
	h := occ.hash() ^ (uint64(pos)*boardSlots+uint64(cell))*0x9e3779b97f4a7c15
	h ^= h >> 33
	return uint32(h) & (cacheCap - 1)
}

func (ps *pathSearch) containsFailed(pos, cell int, occ bitset) bool {
	idx := ps.hashState(pos, cell, occ)
	g := ps.gen
	p := uint16(pos)
	c := uint16(cell)
	for probes := 0; probes < 16; probes++ {
		e := &ps.table[(idx+uint32(probes))&(cacheCap-1)]
		if e.gen != g {
			return false
		}
		if e.pos == p && e.cell == c && e.occupied == occ {
			return true
		}
	}
	return false
}

func (ps *pathSearch) insertFailed(pos, cell int, occ bitset) {
	if ps.size >= (cacheCap*3)/4 {
		return
	}
	idx := ps.hashState(pos, cell, occ)
	g := ps.gen
	p := uint16(pos)
	c := uint16(cell)
	for probes := 0; probes < 16; probes++ {
		e := &ps.table[(idx+uint32(probes))&(cacheCap-1)]
		if e.gen != g {
			e.pos = p
			e.cell = c
			e.occupied = occ
			e.gen = g
			ps.size++
			return
		}
		if e.pos == p && e.cell == c && e.occupied == occ {
			return
		}
	}
}

func (ps *pathSearch) visit(pos, cell int, occ bitset) bool {
	if pos == ps.endPos {
		return true
	}
	occ = occ.and(ps.future[pos])
	if ps.containsFailed(pos, cell, occ) {
		return false
	}
	nextLayer := ps.layers[pos+1]
	nb := &ps.graph[cell]
	for i := 0; i < nb.count; i++ {
		next := nb.cells[i]
		if !nextLayer.test(next) || occ.test(next) {
			continue
		}
		after := occ
		after.set(next)
		if ps.visit(pos+1, next, after) {
			return true
		}
	}
	ps.insertFailed(pos, cell, occ)
	return false
}

func (ps *pathSearch) searchSegment(first, last int, starts []int) bool {
	ps.endPos = last
	ps.nextGen()
	if first == 0 {
		layer0 := ps.layers[0]
		for _, cell := range starts {
			if !layer0.test(cell) {
				continue
			}
			var occ bitset
			occ.set(cell)
			if ps.visit(0, cell, occ) {
				return true
			}
		}
		return false
	}
	layerFirst := ps.layers[first]
	for cell := 0; cell < boardSlots; cell++ {
		if !layerFirst.test(cell) {
			continue
		}
		var occ bitset
		occ.set(cell)
		return ps.visit(first, cell, occ)
	}
	return false
}

func (ps *pathSearch) exists(starts []int) bool {
	n := ps.length
	ps.future[n-1] = bitset{}
	for p := n - 2; p >= 0; p-- {
		ps.future[p] = ps.future[p+1].or(ps.layers[p+1])
	}

	var prefix bitset
	first := 0
	overlap := false
	for p := 0; p < n; p++ {
		lp := ps.layers[p]
		if prefix.and(lp).any() {
			overlap = true
		}
		prefix = prefix.or(lp)

		last := p+1 == n
		if last || (p > first && lp.count() == 1 && prefix.and(ps.future[p]).none()) {
			if overlap && !ps.searchSegment(first, p, starts) {
				return false
			}
			first = p
			prefix = lp
			overlap = false
		}
	}
	return true
}

type board struct {
	digits       [boardSlots]int
	digitMasks   [10]bitset
	cellsByDigit [10][]int
	graph        [boardSlots]neighbors
	windows      [1000]uint16
}

func (b *board) reset(rows [][]byte) {
	b.digitMasks = [10]bitset{}
	for d := 0; d < 10; d++ {
		b.cellsByDigit[d] = b.cellsByDigit[d][:0]
	}
	b.windows = [1000]uint16{}

	side := len(rows)
	for r := range side {
		for c := range side {
			cell := r*stride + c
			d := int(rows[r][c] - '0')
			b.digits[cell] = d
			b.digitMasks[d].set(cell)
			b.cellsByDigit[d] = append(b.cellsByDigit[d], cell)

			nb := &b.graph[cell]
			nb.count = 0
			if c+1 < side {
				nb.cells[nb.count] = cell + 1
				nb.count++
			}
			if c > 0 {
				nb.cells[nb.count] = cell - 1
				nb.count++
			}
			if r+1 < side {
				nb.cells[nb.count] = cell + stride
				nb.count++
			}
			if r > 0 {
				nb.cells[nb.count] = cell - stride
				nb.count++
			}
		}
	}

	for r := range side {
		for c := range side {
			cellB := r*stride + c
			nbB := &b.graph[cellB]
			for i := 0; i < nbB.count; i++ {
				cellC := nbB.cells[i]
				nbC := &b.graph[cellC]
				var lastDigits uint16
				for j := 0; j < nbC.count; j++ {
					cellD := nbC.cells[j]
					if cellD != cellB {
						lastDigits |= 1 << uint(b.digits[cellD])
					}
				}
				middle := 10*b.digits[cellB] + b.digits[cellC]
				for k := 0; k < nbB.count; k++ {
					cellA := nbB.cells[k]
					if cellA != cellC {
						b.windows[100*b.digits[cellA]+middle] |= lastDigits
					}
				}
			}
		}
	}
}

func (b *board) readable(num *fibNumber, ps *pathSearch) bool {
	digits := num.digits
	n := len(digits)
	if n == 1 {
		return b.digitMasks[digits[0]-'0'].any()
	}
	for _, w := range num.windows {
		if (b.windows[w.prefix] & w.lastDigitBit) == 0 {
			return false
		}
	}
	if n == 4 {
		return true
	}

	ps.layers[n-1] = b.digitMasks[digits[n-1]-'0']
	if ps.layers[n-1].none() {
		return false
	}
	for p := n - 2; p >= 0; p-- {
		ps.layers[p] = b.digitMasks[digits[p]-'0'].and(adjacentTo(ps.layers[p+1]))
		if ps.layers[p].none() {
			return false
		}
	}
	for p := 1; p < n; p++ {
		ps.layers[p] = ps.layers[p].and(adjacentTo(ps.layers[p-1]))
		if ps.layers[p].none() {
			return false
		}
	}

	initialDigit := digits[0]
	if ps.layers[n-1].count() < ps.layers[0].count() {
		for l, r := 0, n-1; l < r; l, r = l+1, r-1 {
			ps.layers[l], ps.layers[r] = ps.layers[r], ps.layers[l]
		}
		initialDigit = digits[n-1]
	}

	ps.graph = &b.graph
	ps.length = n
	return ps.exists(b.cellsByDigit[initialDigit-'0'])
}

type fastScanner struct {
	r *bufio.Reader
}

func (fs *fastScanner) nextInt() (int, bool) {
	var b byte
	var err error
	for {
		b, err = fs.r.ReadByte()
		if err != nil {
			return 0, false
		}
		if b > ' ' {
			break
		}
	}
	val := 0
	for b >= '0' && b <= '9' {
		val = val*10 + int(b-'0')
		b, err = fs.r.ReadByte()
		if err != nil {
			break
		}
	}
	return val, true
}

func (fs *fastScanner) readRow(dst []byte) []byte {
	dst = dst[:0]
	var b byte
	var err error
	for {
		b, err = fs.r.ReadByte()
		if err != nil {
			return dst
		}
		if b > ' ' {
			break
		}
	}
	for b > ' ' {
		dst = append(dst, b)
		b, err = fs.r.ReadByte()
		if err != nil {
			break
		}
	}
	return dst
}

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-and-snow-classics
// KoderunAndSnowClassics - problem 5
func KoderunAndSnowClassics() {
	reader := bufio.NewReaderSize(os.Stdin, 1<<20)
	writer := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer writer.Flush()

	sc := fastScanner{r: reader}
	testCount, ok := sc.nextInt()
	if !ok {
		return
	}

	catalog := buildFibCatalog()
	ps := newPathSearch()
	b := &board{}
	rowBuf := make([][]byte, maxSide)
	for i := range rowBuf {
		rowBuf[i] = make([]byte, 0, maxSide)
	}

	ans := make([]int, 0, 256)
	for range testCount {
		side, ok := sc.nextInt()
		if !ok {
			return
		}
		for i := 0; i < side; i++ {
			rowBuf[i] = sc.readRow(rowBuf[i])
		}

		b.reset(rowBuf[:side])
		ans = ans[:0]
		limit := side * side
		for i := range catalog {
			if len(catalog[i].digits) > limit {
				break
			}
			if b.readable(&catalog[i], ps) {
				ans = append(ans, i+1)
			}
		}

		writer.WriteString(strconv.Itoa(len(ans)))
		for _, idx := range ans {
			writer.WriteByte(' ')
			writer.WriteString(strconv.Itoa(idx))
		}
		writer.WriteByte('\n')
	}
}
