package winter2026

import (
	"bufio"
	"io"
	"math/big"
	"os"
	"strings"
)

func decStr(s string) string {
	b := []byte(s)
	i := len(b) - 1
	for i >= 0 && b[i] == '0' {
		b[i] = '9'
		i--
	}
	if i >= 0 {
		b[i]--
	}
	pos := 0
	for pos+1 < len(b) && b[pos] == '0' {
		pos++
	}
	return string(b[pos:])
}

func countUpto(s string) *big.Int {
	total := big.NewInt(0)
	if s == "" || s == "0" {
		return total
	}

	n := len(s)
	one := big.NewInt(1)

	for targetMax := 1; targetMax <= 9; targetMax++ {
		var dp [9][2][2]*big.Int
		for rem := 0; rem < targetMax; rem++ {
			for hasM := 0; hasM < 2; hasM++ {
				for tight := 0; tight < 2; tight++ {
					dp[rem][hasM][tight] = big.NewInt(0)
				}
			}
		}
		dp[0][0][1].Set(one)

		for pos := 0; pos < n; pos++ {
			var nextDP [9][2][2]*big.Int
			for rem := 0; rem < targetMax; rem++ {
				for hasM := 0; hasM < 2; hasM++ {
					for tight := 0; tight < 2; tight++ {
						nextDP[rem][hasM][tight] = big.NewInt(0)
					}
				}
			}

			sDigit := int(s[pos] - '0')

			for rem := 0; rem < targetMax; rem++ {
				for hasM := 0; hasM < 2; hasM++ {
					for tight := 0; tight < 2; tight++ {
						curVal := dp[rem][hasM][tight]
						if curVal.Sign() == 0 {
							continue
						}

						limit := targetMax
						if tight == 1 && sDigit < limit {
							limit = sDigit
						}

						for d := 0; d <= limit; d++ {
							nRem := (rem*10 + d) % targetMax
							nHasM := hasM
							if d == targetMax {
								nHasM = 1
							}
							nTight := 0
							if tight == 1 && d == sDigit {
								nTight = 1
							}
							nextDP[nRem][nHasM][nTight].Add(nextDP[nRem][nHasM][nTight], curVal)
						}
					}
				}
			}

			dp = nextDP
		}

		total.Add(total, dp[0][1][0])
		total.Add(total, dp[0][1][1])
	}

	return total
}

// https://coderun.yandex.ru/seasons/2026-winter/tracks/common/problem/koderun-passes-the-highway
// KoderunPassesTheHighway - problem 3
func KoderunPassesTheHighway() {
	reader := bufio.NewReaderSize(os.Stdin, 1<<20)
	writer := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer writer.Flush()

	var tokens []string
	for len(tokens) < 2 {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			tokens = append(tokens, strings.Fields(line)...)
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return
		}
	}

	if len(tokens) < 2 {
		return
	}

	L := strings.TrimLeft(tokens[0], "0")
	if L == "" {
		L = "0"
	}
	R := strings.TrimLeft(tokens[1], "0")
	if R == "" {
		R = "0"
	}

	ansR := countUpto(R)
	ansL := countUpto(decStr(L))

	ans := new(big.Int).Sub(ansR, ansL)
	writer.WriteString(ans.String())
	writer.WriteByte('\n')
}
