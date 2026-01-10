package main

import (
	"fmt"
	"unicode"
)

type tokenitem struct {
	tokentype  map[string]string // type:paren
	tokenvalue map[string]rune // value:)
}

//TODO: determine input type (mostly a map)
func tokenizer(input string) []tokenitem {
	var current int = 0
	var tokens = make([]tokenitem,0,100)
	var temp tokenitem
	for current < len(input) {
		var curr_char rune = rune(input[current])
		if curr_char == '(' {
			temp.tokentype["type"] = "paren"
			temp.tokenvalue["value"] = '('
			tokens = append(tokens, temp)
			current++
			continue
		}
		if curr_char == ')' {
			temp.tokentype["type"] = "paren"
			temp.tokenvalue["value"] = ')'
			tokens = append(tokens, temp)
			current++
			continue
		}
		if unicode.IsSpace(curr_char) {
			current++
			continue
		}

		if unicode.IsNumber(curr_char) {
			var value rune

			for unicode.IsNumber(curr_char) {
				value += curr_char
				current = current+1
				curr_char = rune(input[current])
			}

			temp.tokentype["type"] = "number"
			temp.tokenvalue["value"] = value
			tokens = append(tokens, temp)

		//TODO: push tokenitem into token array
			continue
		}

		if curr_char == '"'{
			var value rune
			current = current + 1
			curr_char = rune(input[current])
			for curr_char != '"' {
				value += curr_char
				current = current + 1
				curr_char = rune(input[current])
			}
			current = current +1
			curr_char = rune(input[current])

			temp.tokentype["type"] = "string"
			temp.tokenvalue["value"] = value
			tokens = append(tokens, temp)
			continue
		}


		if unicode.IsLetter(curr_char) {
			var value rune

			for unicode.IsLetter(curr_char) {
				value += curr_char
				current = current + 1
				curr_char = rune(input[current])
			}
			temp.tokentype["type"] = "name"
			temp.tokenvalue["value"] = value
			tokens = append(tokens, temp)
			continue
		}

		fmt.Println("I dont know what this character is")

	}
	return tokens
}
