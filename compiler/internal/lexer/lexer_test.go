// lexer_test.go
// Tests for the Project Chand HDL lexer.

package lexer

import (
	"testing"
)

// helper: lex all tokens from source, return slice of TokenTypes
func tokenTypes(src string) []TokenType {
	l := New(src)
	var types []TokenType
	for {
		tok := l.NextToken()
		types = append(types, tok.Type)
		if tok.Type == TOKEN_EOF || tok.Type == TOKEN_ERROR {
			break
		}
	}
	return types
}

// --- Keywords ---
func TestKeywords(t *testing.T) {
	src := "module endmodule input output logic assign always_comb always_ff begin end if else case endcase default posedge negedge"
	expected := []TokenType{
		TOKEN_MODULE, TOKEN_ENDMODULE, TOKEN_INPUT, TOKEN_OUTPUT,
		TOKEN_LOGIC, TOKEN_ASSIGN, TOKEN_ALWAYS_COMB, TOKEN_ALWAYS_FF,
		TOKEN_BEGIN, TOKEN_END, TOKEN_IF, TOKEN_ELSE,
		TOKEN_CASE, TOKEN_ENDCASE, TOKEN_DEFAULT, TOKEN_POSEDGE,
		TOKEN_NEGEDGE, TOKEN_EOF,
	}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- Identifiers ---
func TestIdentifiers(t *testing.T) {
	src := "clk rst ALU_result data_in_7"
	expected := []TokenType{
		TOKEN_IDENT, TOKEN_IDENT, TOKEN_IDENT, TOKEN_IDENT, TOKEN_EOF,
	}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- Unsized numbers ---
func TestNumbers(t *testing.T) {
	src := "0 1 255"
	expected := []TokenType{TOKEN_NUMBER, TOKEN_NUMBER, TOKEN_NUMBER, TOKEN_EOF}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- Sized literals ---
func TestSizedLiterals(t *testing.T) {
	src := "8'b0101 4'hF 8'd255 1'b0"
	expected := []TokenType{
		TOKEN_SIZED_LIT, TOKEN_SIZED_LIT, TOKEN_SIZED_LIT, TOKEN_SIZED_LIT, TOKEN_EOF,
	}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- Operators ---
func TestOperators(t *testing.T) {
	src := "+ - * / % & | ^ ~ && || ! == != > < >= ~& ~| ~^"
	expected := []TokenType{
		TOKEN_PLUS, TOKEN_MINUS, TOKEN_STAR, TOKEN_SLASH, TOKEN_PERCENT,
		TOKEN_AND, TOKEN_OR, TOKEN_XOR, TOKEN_NOT,
		TOKEN_LAND, TOKEN_LOR, TOKEN_LNOT,
		TOKEN_EQ, TOKEN_NEQ,
		TOKEN_GT, TOKEN_LT, TOKEN_GTE,
		TOKEN_NAND, TOKEN_NOR, TOKEN_XNOR,
		TOKEN_EOF,
	}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- Shift operators ---
func TestShiftOperators(t *testing.T) {
	src := ">> << >>> <<<"
	expected := []TokenType{
		TOKEN_SHR, TOKEN_SHL, TOKEN_ASHR, TOKEN_ASHL, TOKEN_EOF,
	}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- <= context: outside always_ff → LTE ---
func TestLTE_OutsideAlwaysFF(t *testing.T) {
	src := "a <= b"
	got := tokenTypes(src)
	// expect IDENT LTE IDENT EOF
	if got[1] != TOKEN_LTE {
		t.Errorf("expected TOKEN_LTE outside always_ff, got %v", got[1])
	}
}

// --- <= context: inside always_ff → NBA ---
func TestNBA_InsideAlwaysFF(t *testing.T) {
	src := "always_ff q <= d"
	got := tokenTypes(src)
	// expect TOKEN_ALWAYS_FF IDENT TOKEN_NBA IDENT EOF
	if got[1] != TOKEN_IDENT {
		t.Errorf("expected IDENT for q, got %v", got[1])
	}
	if got[2] != TOKEN_NBA {
		t.Errorf("expected TOKEN_NBA inside always_ff, got %v", got[2])
	}
}

// --- Comments ---
func TestSingleLineComment(t *testing.T) {
	src := "// this is a comment\nmodule"
	expected := []TokenType{TOKEN_MODULE, TOKEN_EOF}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

func TestBlockComment(t *testing.T) {
	src := "/* this is a\n block comment */\nmodule"
	expected := []TokenType{TOKEN_MODULE, TOKEN_EOF}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- Real HDL snippet ---
func TestANDGate(t *testing.T) {
	src := `module AND_Gate(
		input  logic a,
		input  logic b,
		output logic out
	);
		assign out = a & b;
	endmodule`

	expected := []TokenType{
		TOKEN_MODULE, TOKEN_IDENT, TOKEN_LPAREN,
		TOKEN_INPUT, TOKEN_LOGIC, TOKEN_IDENT, TOKEN_COMMA,
		TOKEN_INPUT, TOKEN_LOGIC, TOKEN_IDENT, TOKEN_COMMA,
		TOKEN_OUTPUT, TOKEN_LOGIC, TOKEN_IDENT,
		TOKEN_RPAREN, TOKEN_SEMI,
		TOKEN_ASSIGN, TOKEN_IDENT, TOKEN_ASSIGN_OP, TOKEN_IDENT, TOKEN_AND, TOKEN_IDENT, TOKEN_SEMI,
		TOKEN_ENDMODULE, TOKEN_EOF,
	}
	got := tokenTypes(src)
	assertTokens(t, expected, got)
}

// --- helper ---
func assertTokens(t *testing.T, expected, got []TokenType) {
	t.Helper()
	if len(got) != len(expected) {
		t.Errorf("length mismatch: expected %d tokens, got %d", len(expected), len(got))
		t.Errorf("expected: %v", expected)
		t.Errorf("got:      %v", got)
		return
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("token[%d]: expected %v, got %v", i, expected[i], got[i])
		}
	}
}
