package main

import (
	"unicode" 
)

type tokenitem struct {
	tokentype string,
	tokenvalue string,
}

//TODO: determine input type (mostly a map)
func tokenizer(input <tftype>) whattoreturn {
	current := 0
	//TODO: convert tokens to a map of struct
	tokens := make([]int,0,10)

	for current < len(input) {
		var char = input[current]
		// so input is a map? 
		if char == "(" {
			//TODO: append struct to tokens

			current++
			continue
		}
		if char == ")" {
			//TODO: apped struct to tokens

			current++
			continue
		}
		const WHITESPACE = /\s/;
		if unicode.IsLetter(WHITESPACE) { 
			current++
			continue
		} 

		const NUMBERS = /[0-9]/; 
		//isn't there supposed to be regex?:w
		for unicode.IsNumber(NUMBERS) {
			value += char
			char = input[++current]
		}

		//TODO: push tokenitem into token array
		continue

