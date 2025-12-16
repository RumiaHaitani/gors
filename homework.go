package main

import (
	"fmt"
	"strings"
	"sync"
)

func ConcurrentWordCount(sentences []string) map[string]int {

	var wg sync.WaitGroup
	var mu sync.Mutex

	words := make(map[string]int)

	for _, sentence := range sentences {

		wg.Add(1)

		go func(s string) {

			defer wg.Done()

			wordFreq := make(map[string]int)
			for _, w := range strings.Fields(s) {
				wordFreq[w]++
			}

			mu.Lock()
			for w, c := range wordFreq {
				words[w] += c
			}
			mu.Unlock()
		}(sentence)

	}

	wg.Wait()
	return words

}

func main() {
	text := []string{
		"quick brown fox",
		"lazy dog",
		"quick brown fox jumps",
		"jumps over lazy dog",
	}
	result := ConcurrentWordCount(text)
	fmt.Println(result)
}

// Здесь используются мютексы вместо каналов потому что с map легче их использовать, мютекс это одна общая мапа, обновляемая на месте, а каналы создают отдельную мапу для каждого предложения
//к тому же мьютексом проще контролировать порядок завершения и не нужно думать о закрытии каналов в правильном порядке

// смотрела решение (мютексы и WaitGroup для меня понятны, но логика даётся с трудом(особенно циклы))
