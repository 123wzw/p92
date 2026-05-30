package algorithm

import (
	"strings"
)

type ScoreMatrix struct {
	Match    int
	Mismatch int
	GapOpen  int
	GapExtend int
}

func DefaultScoreMatrix() ScoreMatrix {
	return ScoreMatrix{
		Match:     2,
		Mismatch: -1,
		GapOpen:  -3,
		GapExtend: -1,
	}
}

type Result struct {
	Score       int
	Identity    float64
	Similarity  float64
	GapOpenings int
	AlignmentA  string
	AlignmentB  string
}

const (
	dirNone = 0
	dirDiag = 1
	dirUp   = 2
	dirLeft = 3
)

func Align(seqA, seqB string, matrix ScoreMatrix) Result {
	a := strings.ToUpper(seqA)
	b := strings.ToUpper(seqB)
	m := len(a)
	n := len(b)

	if m == 0 || n == 0 {
		return Result{}
	}

	h := make([][]int, m+1)
	e := make([][]int, m+1)
	f := make([][]int, m+1)
	trace := make([][]int, m+1)
	for i := 0; i <= m; i++ {
		h[i] = make([]int, n+1)
		e[i] = make([]int, n+1)
		f[i] = make([]int, n+1)
		trace[i] = make([]int, n+1)
	}

	for i := 1; i <= m; i++ {
		e[i][0] = matrix.GapOpen + matrix.GapExtend*int(i)
	}
	for j := 1; j <= n; j++ {
		f[0][j] = matrix.GapOpen + matrix.GapExtend*int(j)
	}

	maxScore := 0
	maxI, maxJ := 0, 0

	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			score := matrix.Mismatch
			if a[i-1] == b[j-1] {
				score = matrix.Match
			}

			diag := h[i-1][j-1] + score

			e[i][j] = h[i-1][j] + matrix.GapOpen + matrix.GapExtend
			if v := e[i-1][j] + matrix.GapExtend; v > e[i][j] {
				e[i][j] = v
			}

			f[i][j] = h[i][j-1] + matrix.GapOpen + matrix.GapExtend
			if v := f[i][j-1] + matrix.GapExtend; v > f[i][j] {
				f[i][j] = v
			}

			h[i][j] = 0
			trace[i][j] = dirNone

			if diag > h[i][j] {
				h[i][j] = diag
				trace[i][j] = dirDiag
			}
			if e[i][j] > h[i][j] {
				h[i][j] = e[i][j]
				trace[i][j] = dirUp
			}
			if f[i][j] > h[i][j] {
				h[i][j] = f[i][j]
				trace[i][j] = dirLeft
			}

			if h[i][j] > maxScore {
				maxScore = h[i][j]
				maxI = i
				maxJ = j
			}
		}
	}

	var alignA, alignB []byte
	i, j := maxI, maxJ
	matches := 0
	similar := 0
	gapOpens := 0

	for i > 0 && j > 0 && h[i][j] > 0 {
		if trace[i][j] == dirDiag {
			alignA = append(alignA, a[i-1])
			alignB = append(alignB, b[j-1])
			if a[i-1] == b[j-1] {
				matches++
				similar++
			} else if isSimilar(a[i-1], b[j-1]) {
				similar++
			}
			i--
			j--
		} else if trace[i][j] == dirUp {
			alignA = append(alignA, a[i-1])
			alignB = append(alignB, '-')
			if i == maxI || alignA[len(alignA)-2] != '-' {
				gapOpens++
			}
			i--
		} else if trace[i][j] == dirLeft {
			alignA = append(alignA, '-')
			alignB = append(alignB, b[j-1])
			if j == maxJ || alignB[len(alignB)-2] != '-' {
				gapOpens++
			}
			j--
		} else {
			break
		}
	}

	reverse(alignA)
	reverse(alignB)

	alignLen := len(alignA)
	var identity, similarity float64
	if alignLen > 0 {
		identity = float64(matches) / float64(alignLen) * 100.0
		similarity = float64(similar) / float64(alignLen) * 100.0
	}

	return Result{
		Score:       maxScore,
		Identity:    identity,
		Similarity:  similarity,
		GapOpenings: gapOpens,
		AlignmentA:  string(alignA),
		AlignmentB:  string(alignB),
	}
}

func isSimilar(a, b byte) bool {
	purines := map[byte]bool{'A': true, 'G': true}
	pyrimidines := map[byte]bool{'C': true, 'T': true}
	if purines[a] && purines[b] {
		return true
	}
	if pyrimidines[a] && pyrimidines[b] {
		return true
	}
	return false
}

func reverse(b []byte) {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
}

func AlignFragments(fragsA, fragsB []string, matrix ScoreMatrix) Result {
	var best Result
	best.Score = -1 << 60

	for _, fa := range fragsA {
		for _, fb := range fragsB {
			r := Align(fa, fb, matrix)
			if r.Score > best.Score {
				best = r
			}
		}
	}

	if best.Score == -1<<60 {
		return Result{}
	}

	return best
}

func ComputeSimilarityMatrix(results []Result, names []string) [][]float64 {
	n := len(names)
	mat := make([][]float64, n)
	for i := 0; i < n; i++ {
		mat[i] = make([]float64, n)
	}

	idx := 0
	for i := 0; i < n; i++ {
		mat[i][i] = 100.0
		for j := i + 1; j < n; j++ {
			if idx < len(results) {
				mat[i][j] = results[idx].Similarity
				mat[j][i] = results[idx].Similarity
				idx++
			}
		}
	}

	return mat
}
