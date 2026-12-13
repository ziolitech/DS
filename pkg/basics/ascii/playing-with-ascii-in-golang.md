# Playing with ASCII in Go

In Go, **strings are read-only slices of bytes (`byte`)**, and because UTF-8 is backward-compatible with 7-bit ASCII, working with ASCII values comes down to simple integer and `byte` conversions.

## 1. Converting Between Characters and ASCII Values

Character literals in Go (like `'A'`) default to the `rune` type (an alias for `int32`), while indexing a string (`s[i]`) yields a `byte` (an alias for `uint8`). Both convert directly to and from integers.

```go
package main

import "fmt"

func main() {
	// Character to ASCII code
	ch := 'A'
	fmt.Printf("Char: %c -> ASCII: %d\n", ch, ch) // 65

	// ASCII code to Character
	code := 97
	fmt.Printf("ASCII: %d -> Char: %c\n", code, byte(code)) // 'a'

	// String to ASCII byte slice
	word := "Go!"
	bytes := []byte(word)
	fmt.Println("Byte slice:", bytes) // [71 111 33]
}
```

## 2. ASCII Arithmetic & Manipulation

Because ASCII characters are ordered sequentially in the table, you can perform math directly on `byte` values—useful for case shifting, parsing digits, or simple ciphers.

- **Case conversion.** Uppercase (`'A'` = 65) and lowercase (`'a'` = 97) letters differ by `32` (or bitmask `0x20`).
- **Digit parsing.** Subtracting `'0'` (48) from an ASCII digit byte gives its actual integer value.

```go
// Lowercase to Uppercase
lower := byte('g')
upper := lower - ('a' - 'A') // 103 - 32 = 71 ('G')

// ASCII digit to int
digitChar := byte('7')
num := int(digitChar - '0') // 55 - 48 = 7

// Caesar cipher shift (wraps A-Z)
shifted := 'A' + (('Z'-'A'+3)%26) // 'C'
```

## 3. Checking & Escaping ASCII

Go does not have a dedicated ASCII type, so validating or formatting ASCII relies on standard library checks:

- **Check if a string is pure ASCII.** Compare each byte against `unicode.MaxASCII` (`127`).
- **Escape non-ASCII characters.** Use `strconv.QuoteToASCII()` or `fmt.Printf("%+q", s)` to safely render non-ASCII runes as `\u` escape sequences.

```go
package main

import (
	"fmt"
	"strconv"
	"unicode"
)

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > unicode.MaxASCII {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(isASCII("Hello"))                  // true
	fmt.Println(isASCII("Hello 世界"))               // false
	fmt.Println(strconv.QuoteToASCII("Hello 世界")) // "Hello \u4e16\u754c"
}
```

## 4. Fun Mini-Project: Print an ASCII Table

You can loop through printable ASCII codes (`32` to `126`) to generate a quick reference chart in your terminal:

```go
package main

import "fmt"

func main() {
	for i := 32; i <= 126; i++ {
		fmt.Printf("%3d: %c  ", i, i)
		if (i-31)%8 == 0 {
			fmt.Println()
		}
	}
}
```
