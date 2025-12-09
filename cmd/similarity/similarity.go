package main

import (
	"fmt"
	"slices"

	"github.com/n0madic/go-glove"
)

type result struct {
	Word  string
	Score float64
}

// similarity finds top words semantically similar to the result of the vector operation: a - b + c.
func similarity(model *glove.GloVe, a, b, c string) {
	w1, _ := model.GetWordVector(a)
	w2, _ := model.GetWordVector(b)
	w3, _ := model.GetWordVector(c)

	target := make([]float64, model.VectorSize)
	for i := range target {
		target[i] = w1[i] - w2[i] + w3[i]
	}

	dist := cosineDistances(model, target)

	sortDescending(dist)
	print(dist[:5])
}

func main() {
	model := glove.NewGloVe()
	must(model.LoadVectors("glove.6B.50d.txt"))

	similarity(model, "king", "he", "she")
}

func cosineDistances(model *glove.GloVe, target []float64) []result {
	results := make([]result, 0, model.VocabSize)
	for word := range model.Vocab {
		vec, _ := model.GetWordVector(word)
		results = append(results, result{
			Word:  word,
			Score: glove.CosineSimilarity(target, vec),
		})
	}
	return results
}

func print(results []result) {
	for _, r := range results {
		fmt.Printf("%s: %.4f\n", r.Word, r.Score)
	}
}

func sortDescending(results []result) {
	slices.SortFunc(results, func(a, b result) int {
		return -int(1e3 * (a.Score - b.Score))
	})
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
