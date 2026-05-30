package fasta

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

type Sequence struct {
	Name    string
	Content string
}

func Parse(r io.Reader) ([]Sequence, error) {
	scanner := bufio.NewScanner(r)
	var sequences []Sequence
	var current *Sequence

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, ">") {
			if current != nil {
				sequences = append(sequences, *current)
			}
			name := strings.TrimSpace(strings.TrimPrefix(line, ">"))
			current = &Sequence{Name: name}
		} else {
			if current == nil {
				return nil, fmt.Errorf("sequence data found before header")
			}
			current.Content += strings.Map(func(r rune) rune {
				if unicode.IsSpace(r) {
					return -1
				}
				return r
			}, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if current != nil {
		sequences = append(sequences, *current)
	}

	if len(sequences) == 0 {
		return nil, fmt.Errorf("no sequences found in input")
	}

	return sequences, nil
}

func ParseFile(path string) ([]Sequence, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

func Validate(seq Sequence) error {
	if seq.Name == "" {
		return fmt.Errorf("sequence has empty name")
	}
	if len(seq.Content) == 0 {
		return fmt.Errorf("sequence %q has empty content", seq.Name)
	}
	for i, ch := range seq.Content {
		switch ch {
		case 'A', 'T', 'G', 'C', 'N', 'a', 't', 'g', 'c', 'n':
		default:
			return fmt.Errorf("sequence %q contains invalid character %q at position %d", seq.Name, ch, i)
		}
	}
	return nil
}

func Fragment(seq Sequence, size int) []Sequence {
	if size <= 0 {
		return nil
	}
	if len(seq.Content) <= size {
		return []Sequence{seq}
	}

	overlap := size / 2
	step := size - overlap
	if step <= 0 {
		step = 1
	}

	var fragments []Sequence
	content := seq.Content
	pos := 0

	for pos < len(content) {
		end := pos + size
		if end > len(content) {
			end = len(content)
		}
		frag := Sequence{
			Name:    fmt.Sprintf("%s_fragment_%d", seq.Name, len(fragments)+1),
			Content: content[pos:end],
		}
		fragments = append(fragments, frag)
		if end == len(content) {
			break
		}
		pos += step
	}

	return fragments
}
