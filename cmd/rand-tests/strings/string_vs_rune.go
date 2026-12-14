package main

import (
	"fmt"
	"unicode/utf8"
)

func testRuneAndString() {
	s := "Hello, 世界"

	s1 := "G🚀0"

	for i, r := range s1 {
		// r is of type rune (int32)
		fmt.Printf("Byte Index: %d | Char: %c | Rune Value: %d | Type: %T\n", i, r, r, r)
	}

	// BAD: Iterates over individual bytes (garbles '世界')
	for i := 0; i < len(s); i++ {
		fmt.Printf("%c ", s[i])
		// if i == len(s)-1 {
		// ATTENTION : THIS IS INVALID .. you cannot modify a string They are immutable.
		// 	s[i] = 'h'
		// }
	}

	// GOOD: Decodes complete runes
	for index, r := range s {
		// index jumps by the byte width of each rune (0, 1, 2, 3, 4, 5, 6, 7, 10)
		fmt.Printf("Byte index %d: %c (Unicode: %U)\n", index, r, r)
	}
}

func main() {
	// testRuneAndString()
	// doSomeFun()
	basicTest()
}

func doSomeFun() {
	s := "G☺"

	fmt.Println("len(s):", len(s))
	fmt.Println("utf8.RuneCountInString(s):", utf8.RuneCountInString(s))

	fmt.Println("s[0]:", s[0])
	fmt.Println("s[1]:", s[1])

	fmt.Println("[]rune(s)[0]:", []rune(s)[0])
	fmt.Println("[]rune(s)[1]:", []rune(s)[1])

	fmt.Println("Iterating over s:")
	for i, x := range s {
		fmt.Println(i, x)
	}
}

func basicTest() {
	// Character to ASCII code
	ch := 'A'
	fmt.Printf("Char: %c -> ASCII: %d\n", ch, ch) // 65

	// ASCII code to Character
	code := 97
	fmt.Printf("ASCII: %d -> Char: %c\n", code, byte(code)) // 'a'

	// String to ASCII byte slice
	word := "Go!😄"
	bytes := []byte(word)
	fmt.Println("Byte slice:", bytes) // [71 111 33]
	for i := range bytes {
		fmt.Printf(" Byte Char is %c : \n", bytes[i])
	}

	runes := []rune(word)
	fmt.Println("Rune slice:", runes)
	for i := range runes {
		fmt.Printf(" Rune Char is %c : \n", runes[i])
	}
	/*
		 Here is the output : Byte gives wrong char decipher.
				go run string_vs_rune.go
			Char: A -> ASCII: 65
			ASCII: 97 -> Char: a
			Byte slice: [71 111 33 240 159 152 132]
			 Byte Char is G :
			 Byte Char is o :
			 Byte Char is ! :
			 Byte Char is ð :
			 Byte Char is  :
			 Byte Char is  :
			 Byte Char is  :
			Rune slice: [71 111 33 128516]
			 Rune Char is G :
			 Rune Char is o :
			 Rune Char is ! :
			 Rune Char is 😄 :
	*/
}
