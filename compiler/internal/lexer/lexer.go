// lexer.go
// Lexer for the Project Chand HDL.
// Reads raw HDL source and produces a stream of tokens for the parser.
// Handles context-dependent <= resolution (NBA vs LTE) via insideAlwaysFF flag.

package lexer

import "fmt"

// Lexer holds the state of the scanning process.
type Lexer struct {
	src            []rune // full source code as runes (supports unicode identifiers)
	pos            int    // current position in src
	line           int    // current line number (1-indexed)
	col            int    // current column number (1-indexed)
	insideAlwaysFF bool   // true when scanning inside always_ff block — affects <= resolution
}

// New creates a new Lexer from raw HDL source text.
func New(source string) *Lexer {
	return &Lexer{
		src:  []rune(source),
		pos:  0,
		line: 1,
		col:  1,
	}
}

// NextToken scans and returns the next token from the source.
// This is the main entry point — call repeatedly until TOKEN_EOF.
func (l *Lexer) NextToken() Token {
	l.skipWhitespaceAndComments()

	// record start position for the token
	line := l.line
	col := l.col

	if l.pos >= len(l.src) {
		return Token{Type: TOKEN_EOF, Line: line, Col: col}
	}

	c := l.current()

	// identifier or keyword
	if isLetter(c) {
		return l.scanIdentifierOrKeyword()
	}

	// number or sized literal (e.g. 8'b0101)
	if isDigit(c) {
		return l.scanNumberOrSizedLit()
	}

	// everything else is a symbol
	return l.scanSymbol()
}

// ----------------------------
// Core scanning methods
// ----------------------------

// scanIdentifierOrKeyword scans a full word and checks if it's a keyword.
func (l *Lexer) scanIdentifierOrKeyword() Token {
	line, col := l.line, l.col
	start := l.pos

	for l.pos < len(l.src) && (isLetter(l.src[l.pos]) || isDigit(l.src[l.pos])) {
		l.advance()
	}

	word := string(l.src[start:l.pos])

	// check keyword map
	if tt, ok := keywords[word]; ok {
		// track always_ff context for <= resolution
		if tt == TOKEN_ALWAYS_FF {
			l.insideAlwaysFF = true
		}
		return Token{Type: tt, Value: word, Line: line, Col: col}
	}

	return Token{Type: TOKEN_IDENT, Value: word, Line: line, Col: col}
}

// scanNumberOrSizedLit scans an unsized number or a sized literal like 8'b0101.
func (l *Lexer) scanNumberOrSizedLit() Token {
	line, col := l.line, l.col
	start := l.pos

	// consume digits (the size part e.g. 8 in 8'b0101)
	for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
		l.advance()
	}

	// check if this is a sized literal (next char is ')
	if l.pos < len(l.src) && l.src[l.pos] == '\'' {
		l.advance() // consume '

		// base specifier must follow: b, h, d, o
		if l.pos >= len(l.src) || !isBaseChar(l.src[l.pos]) {
			return l.errorToken(line, col, "expected base specifier (b, h, d, o) after '")
		}
		l.advance() // consume base char

		// consume the value digits/letters
		if l.pos >= len(l.src) || !isHexDigit(l.src[l.pos]) {
			return l.errorToken(line, col, "expected value after base specifier")
		}
		for l.pos < len(l.src) && (isHexDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
			l.advance() // _ allowed as separator e.g. 8'b0000_1111
		}

		return Token{Type: TOKEN_SIZED_LIT, Value: string(l.src[start:l.pos]), Line: line, Col: col}
	}

	// plain unsized number
	return Token{Type: TOKEN_NUMBER, Value: string(l.src[start:l.pos]), Line: line, Col: col}
}

// scanSymbol scans all single and multi-character symbols/operators.
func (l *Lexer) scanSymbol() Token {
	line, col := l.line, l.col
	c := l.current()
	l.advance() // consume current char

	switch c {

	// --- Punctuation ---
	case '(':
		return Token{Type: TOKEN_LPAREN, Value: "(", Line: line, Col: col}
	case ')':
		return Token{Type: TOKEN_RPAREN, Value: ")", Line: line, Col: col}
	case '[':
		return Token{Type: TOKEN_LBRACKET, Value: "[", Line: line, Col: col}
	case ']':
		return Token{Type: TOKEN_RBRACKET, Value: "]", Line: line, Col: col}
	case '{':
		return Token{Type: TOKEN_LBRACE, Value: "{", Line: line, Col: col}
	case '}':
		return Token{Type: TOKEN_RBRACE, Value: "}", Line: line, Col: col}
	case ';':
		// end of always_ff block detected via end keyword, but ; after endmodule resets too
		return Token{Type: TOKEN_SEMI, Value: ";", Line: line, Col: col}
	case ',':
		return Token{Type: TOKEN_COMMA, Value: ",", Line: line, Col: col}
	case ':':
		return Token{Type: TOKEN_COLON, Value: ":", Line: line, Col: col}
	case '@':
		return Token{Type: TOKEN_AT, Value: "@", Line: line, Col: col}
	case '?':
		return Token{Type: TOKEN_QUESTION, Value: "?", Line: line, Col: col}

	// --- Assignment ---
	case '=':
		if l.match('=') {
			return Token{Type: TOKEN_EQ, Value: "==", Line: line, Col: col}
		}
		return Token{Type: TOKEN_ASSIGN_OP, Value: "=", Line: line, Col: col}

	// --- ! and != ---
	case '!':
		if l.match('=') {
			return Token{Type: TOKEN_NEQ, Value: "!=", Line: line, Col: col}
		}
		return Token{Type: TOKEN_LNOT, Value: "!", Line: line, Col: col}

	// --- Arithmetic ---
	case '+':
		return Token{Type: TOKEN_PLUS, Value: "+", Line: line, Col: col}
	case '-':
		return Token{Type: TOKEN_MINUS, Value: "-", Line: line, Col: col}
	case '*':
		return Token{Type: TOKEN_STAR, Value: "*", Line: line, Col: col}
	case '/':
		return Token{Type: TOKEN_SLASH, Value: "/", Line: line, Col: col}
	case '%':
		return Token{Type: TOKEN_PERCENT, Value: "%", Line: line, Col: col}

	// --- > >= >>> ---
	case '>':
		if l.match('>') {
			if l.match('>') {
				return Token{Type: TOKEN_ASHR, Value: ">>>", Line: line, Col: col}
			}
			return Token{Type: TOKEN_SHR, Value: ">>", Line: line, Col: col}
		}
		if l.match('=') {
			return Token{Type: TOKEN_GTE, Value: ">=", Line: line, Col: col}
		}
		return Token{Type: TOKEN_GT, Value: ">", Line: line, Col: col}

	// --- < <= <<< ---
	// context-dependent: inside always_ff → NBA, outside → LTE
	case '<':
		if l.match('<') {
			if l.match('<') {
				return Token{Type: TOKEN_ASHL, Value: "<<<", Line: line, Col: col}
			}
			return Token{Type: TOKEN_SHL, Value: "<<", Line: line, Col: col}
		}
		if l.match('=') {
			// KEY: resolve <= based on context
			if l.insideAlwaysFF {
				return Token{Type: TOKEN_NBA, Value: "<=", Line: line, Col: col}
			}
			return Token{Type: TOKEN_LTE, Value: "<=", Line: line, Col: col}
		}
		return Token{Type: TOKEN_LT, Value: "<", Line: line, Col: col}

	// --- Bitwise: & && ~& ---
	case '&':
		if l.match('&') {
			return Token{Type: TOKEN_LAND, Value: "&&", Line: line, Col: col}
		}
		return Token{Type: TOKEN_AND, Value: "&", Line: line, Col: col}

	// --- Bitwise: | || ~| ---
	case '|':
		if l.match('|') {
			return Token{Type: TOKEN_LOR, Value: "||", Line: line, Col: col}
		}
		return Token{Type: TOKEN_OR, Value: "|", Line: line, Col: col}

	// --- Bitwise: ^ ---
	case '^':
		return Token{Type: TOKEN_XOR, Value: "^", Line: line, Col: col}

	// --- ~ ~& ~| ~^ ---
	case '~':
		if l.match('&') {
			return Token{Type: TOKEN_NAND, Value: "~&", Line: line, Col: col}
		}
		if l.match('|') {
			return Token{Type: TOKEN_NOR, Value: "~|", Line: line, Col: col}
		}
		if l.match('^') {
			return Token{Type: TOKEN_XNOR, Value: "~^", Line: line, Col: col}
		}
		return Token{Type: TOKEN_NOT, Value: "~", Line: line, Col: col}
	}

	// unrecognized character
	return l.errorToken(line, col, fmt.Sprintf("illegal character '%c'", c))
}

// ----------------------------
// Whitespace & Comments
// ----------------------------

// skipWhitespaceAndComments skips spaces, tabs, newlines, // comments, and /* */ comments.
func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.src) {
		c := l.src[l.pos]

		// whitespace
		if c == ' ' || c == '\t' || c == '\r' {
			l.advance()
			continue
		}
		if c == '\n' {
			l.line++
			l.col = 1
			l.pos++
			continue
		}

		// single-line comment //
		if c == '/' && l.peek(1) == '/' {
			for l.pos < len(l.src) && l.src[l.pos] != '\n' {
				l.pos++
			}
			continue
		}

		// block comment /* */
		if c == '/' && l.peek(1) == '*' {
			l.pos += 2 // consume /*
			for l.pos < len(l.src) {
				if l.src[l.pos] == '*' && l.peek(1) == '/' {
					l.pos += 2 // consume */
					break
				}
				if l.src[l.pos] == '\n' {
					l.line++
					l.col = 1
				}
				l.pos++
			}
			continue
		}

		break
	}
}

// ----------------------------
// Helper methods
// ----------------------------

// current returns the character at the current position without consuming it.
func (l *Lexer) current() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

// advance moves forward one character, updating line/col tracking.
func (l *Lexer) advance() {
	if l.pos < len(l.src) {
		if l.src[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}
}

// peek looks ahead by offset without consuming.
func (l *Lexer) peek(offset int) rune {
	pos := l.pos + offset
	if pos >= len(l.src) {
		return 0
	}
	return l.src[pos]
}

// match consumes the next character only if it matches expected.
// Used for two-character operators like ==, !=, <=, >=, >>, <<.
func (l *Lexer) match(expected rune) bool {
	if l.pos < len(l.src) && l.src[l.pos] == expected {
		l.advance()
		return true
	}
	return false
}

// errorToken creates a TOKEN_ERROR with a message.
func (l *Lexer) errorToken(line, col int, msg string) Token {
	return Token{Type: TOKEN_ERROR, Value: msg, Line: line, Col: col}
}

// ----------------------------
// Character classification
// ----------------------------

func isLetter(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func isHexDigit(c rune) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// isBaseChar checks for valid base specifiers in sized literals: b, h, d, o (and uppercase).
func isBaseChar(c rune) bool {
	return c == 'b' || c == 'B' ||
		c == 'h' || c == 'H' ||
		c == 'd' || c == 'D' ||
		c == 'o' || c == 'O'
}
