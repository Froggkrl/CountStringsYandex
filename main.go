// Во входном файле записан текст. Словом считается последовательность непробельных символов, идущих подряд.
// Слова разделены одним или большим числом пробелов, переводами строк или символами конца строки.
// Определите, сколько различных слов содержится в этом тексте.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	const maxBuf = 1024 * 1024
	buf := make([]byte, maxBuf)
	scanner.Buffer(buf, maxBuf)

	uniqueWords := make(map[string]bool)

	for scanner.Scan() {
		wordsDir := strings.TrimSpace(scanner.Text())
		words := strings.Fields(wordsDir)
		for _, word := range words {
			uniqueWords[word] = true
		}
	}
	fmt.Println(len(uniqueWords))
}
