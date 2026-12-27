package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

func main() {
	minLen := flag.Int("min-len", 0, "minimum token length (0 = no minimum)")
	maxLen := flag.Int("max-len", 0, "maximum token length (0 = no maximum)")
	flag.Parse()
	if *minLen < 0 || *maxLen < 0 {
		log.Fatal("min-len and max-len must be >= 0")
	}
	if *maxLen > 0 && *minLen > *maxLen {
		log.Fatal("min-len cannot be greater than max-len")
	}

	list := make(map[string]struct{}) // store the output lines to check for dupes
	s := bufio.NewScanner(os.Stdin)
	buf := make([]byte, 0, 64*1024)
	s.Buffer(buf, 30*1024*1024) // 30mb buffer
	r := regexp.MustCompile(`[a-zA-Z0-9\.\-\_\/]+`)
	for s.Scan() {
		process(s.Text(), list, r, *minLen, *maxLen)
	}
	if s.Err() != nil {
		log.Printf("Error: %s\n", s.Err())
	}
}

func process(text string, list map[string]struct{}, r *regexp.Regexp, minLen, maxLen int) {
	for _, match := range r.FindAllString(text, -1) {
		if match != "" {
			if strings.Contains(match, ".") {
				splitBy(match, ".", list, minLen, maxLen)
			}
			if strings.Contains(match, "/") {
				splitBy(match, "/", list, minLen, maxLen)
			}
			printIfUnique(match, list, minLen, maxLen)
		}
	}
}

func splitBy(text string, split string, list map[string]struct{}, minLen, maxLen int) {
	splitString := strings.Split(text, split)
	for _, match := range splitString {
		if match != "" {
			printIfUnique(match, list, minLen, maxLen)
		}
	}
}

func removeSlashPrefix(text string) string {
	for {
		if strings.HasPrefix(text, "/") {
			_, i := utf8.DecodeRuneInString(text)
			text = text[i:]
			continue
		}
		break
	}
	return text
}

func printIfUnique(text string, list map[string]struct{}, minLen, maxLen int) {
	text = removeSlashPrefix(text)
	if text == "" {
		return
	}
	if minLen > 0 && len(text) < minLen {
		return
	}
	if maxLen > 0 && len(text) > maxLen {
		return
	}
	if _, ok := list[text]; !ok {
		fmt.Println(text)
		list[text] = struct{}{}
	}
}
