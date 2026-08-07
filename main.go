package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

// 统计一段文本的行数、单词数、字符数（按 rune 算，中文也算一个）。
func countText(s string) (lines, words, chars int) {
	if s == "" {
		return 0, 0, 0
	}
	// 去掉末尾换行再数，避免 "a\nb\n" 被算成 3 行
	trimmed := strings.TrimRight(s, "\n")
	lines = strings.Count(trimmed, "\n") + 1
	chars = len([]rune(s))
	// 单词按空白切，连续的空白当一个分隔
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r)
	})
	words = len(fields)
	return
}

func main() {
	args := os.Args[1:]
	var texts []string
	for _, a := range args {
		if a == "-h" || a == "--help" {
			fmt.Println("go-wcount 统计行/词/字数")
			fmt.Println("用法: go-wcount <文本> ...  或  管道 | go-wcount")
			return
		}
		texts = append(texts, a)
	}

	if len(texts) == 0 {
		scanner := bufio.NewScanner(os.Stdin)
		var b strings.Builder
		for scanner.Scan() {
			b.WriteString(scanner.Text())
			b.WriteString("\n")
		}
		texts = []string{b.String()}
	}

	for _, t := range texts {
		l, w, c := countText(t)
		fmt.Printf("行:%d  词:%d  字:%d\n", l, w, c)
	}
}
