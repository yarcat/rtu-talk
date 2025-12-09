package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"unicode/utf8"
)

const (
	CorpusURL = "https://www.gutenberg.org/cache/epub/1342/pg1342.txt"
	//CorpusURL = "https://en.wikipedia.org/wiki/The_Warlock_in_Spite_of_Himself"
	//CorpusURL = "text.txt"
	OutputLen = 2000
)

func main() {
	data := must(fetch(CorpusURL))
	//data := must(os.ReadFile(CorpusURL))
	data = normalize(data)

	words := bytes.Fields(data)
	rand.Shuffle(len(words), func(i, j int) {
		words[i], words[j] = words[j], words[i]
	})
	var (
		seed  string
		order int
	)
	const minLen, maxLen = 5, 8
	for _, w := range words {
		if n := utf8.RuneCount(w); minLen <= n && n <= maxLen {
			seed, order = string(w), n
			break
		}
	}
	if order == 0 {
		panic("empty seed")
	}

	model := buildModel([]rune(string(data)), order)
	fmt.Println(generateText(model, seed, OutputLen))
}

func buildModel(text []rune, order int) map[string][]rune {
	model := map[string][]rune{}
	state := text[:order] // Initial n-gram state.

	for _, nextChar := range text[order:] {
		// State: "hel" -> append: "l".
		model[string(state)] = append(model[string(state)], nextChar)
		// Advance state: "ell".
		state = append(state[1:], nextChar)
	}

	return model
}

func generateText(model map[string][]rune, seed string, outLen int) string {
	state := []rune(seed)
	out := state

	for len(out) < outLen {
		// Get possible next characters.
		nextChars := model[string(state)]
		if len(nextChars) == 0 {
			return string(out)
		}
		// Pick one randomly.
		nextChar := nextChars[rand.Intn(len(nextChars))]
		// Append and advance the state.
		out = append(out, nextChar)
		state = append(state[1:], nextChar)
	}

	return string(out)
}

func normalize(data []byte) []byte {
	var b bytes.Buffer
	for seq := range bytes.FieldsSeq(data) {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.Write(seq)
	}
	return b.Bytes()
}

func fetch(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
