// token.go
// Defines all token types and the Token struct for the Project Chand HDL lexer.
// Tokens are the smallest meaningful units produced by the lexer from raw HDL source.

package lexer

// TokenType represents the category of a scanned token.
type TokenType int

const (

	// -------------------------
	// Special tokens
	// -------------------------
	TOKEN_EOF   TokenType = iota // end of input
	TOKEN_ERROR                  // illegal or unrecognized character

	// -------------------------
	// Literals & Identifiers
	// -------------------------
	TOKEN_IDENT     // identifier e.g. clk, rst, ALU_result
	TOKEN_NUMBER    // unsized integer literal e.g. 0, 1, 255
	TOKEN_SIZED_LIT // sized literal e.g. 8'b0101, 4'hF, 8'd255

	// -------------------------
	// Keywords
	// -------------------------
	TOKEN_MODULE      // module
	TOKEN_ENDMODULE   // endmodule
	TOKEN_INPUT       // input
	TOKEN_OUTPUT      // output
	TOKEN_INOUT       // inout  (reserved, bidirectional port)
	TOKEN_LOGIC       // logic
	TOKEN_ASSIGN      // assign (continuous assignment)
	TOKEN_ALWAYS_COMB // always_comb
	TOKEN_ALWAYS_FF   // always_ff
	TOKEN_BEGIN       // begin
	TOKEN_END         // end
	TOKEN_IF          // if
	TOKEN_ELSE        // else
	TOKEN_CASE        // case
	TOKEN_ENDCASE     // endcase
	TOKEN_DEFAULT     // default
	TOKEN_POSEDGE     // posedge
	TOKEN_NEGEDGE     // negedge

	// -------------------------
	// Bitwise operators
	// -------------------------
	TOKEN_AND  // &
	TOKEN_OR   // |
	TOKEN_XOR  // ^
	TOKEN_NOT  // ~
	TOKEN_NAND // ~&
	TOKEN_NOR  // ~|
	TOKEN_XNOR // ~^

	// -------------------------
	// Logical operators
	// -------------------------
	TOKEN_LAND // &&
	TOKEN_LOR  // ||
	TOKEN_LNOT // !

	// -------------------------
	// Arithmetic operators
	// -------------------------
	TOKEN_PLUS    // +
	TOKEN_MINUS   // -
	TOKEN_STAR    // *
	TOKEN_SLASH   // /
	TOKEN_PERCENT // %

	// -------------------------
	// Shift operators
	// -------------------------
	TOKEN_SHR  // >>   logical shift right
	TOKEN_SHL  // <<   logical shift left
	TOKEN_ASHR // >>>  arithmetic shift right
	TOKEN_ASHL // <<<  arithmetic shift left

	// -------------------------
	// Comparison operators
	// -------------------------
	TOKEN_EQ  // ==
	TOKEN_NEQ // !=
	TOKEN_GT  // >
	TOKEN_LT  //
	TOKEN_GTE // >=
	TOKEN_LTE // <=  (comparison context, outside always_ff)
	TOKEN_NBA // <=  (non-blocking assignment, inside always_ff only)

	// -------------------------
	// Assignment operators
	// -------------------------
	TOKEN_ASSIGN_OP // =  blocking assignment (assign, always_comb)

	// -------------------------
	// Punctuation & delimiters
	// -------------------------
	TOKEN_LPAREN     // (
	TOKEN_RPAREN     // )
	TOKEN_LBRACKET   // [
	TOKEN_RBRACKET   // ]
	TOKEN_LBRACE     // {   used for concatenation e.g. {a, b, c}
	TOKEN_RBRACE     // }
	TOKEN_SEMI       // ;
	TOKEN_COMMA      // ,
	TOKEN_COLON      // :
	TOKEN_AT         // @   sensitivity list trigger e.g. always_ff @(posedge clk)
	TOKEN_QUESTION   // ?   ternary operator e.g. sel ? a : b
	TOKEN_APOSTROPHE // '  literal size separator e.g. 8'b0101
)

// keywords maps HDL keyword strings to their corresponding TokenType.
// Used by the lexer to distinguish keywords from plain identifiers.
var keywords = map[string]TokenType{
	"module":      TOKEN_MODULE,
	"endmodule":   TOKEN_ENDMODULE,
	"input":       TOKEN_INPUT,
	"output":      TOKEN_OUTPUT,
	"inout":       TOKEN_INOUT,
	"logic":       TOKEN_LOGIC,
	"assign":      TOKEN_ASSIGN,
	"always_comb": TOKEN_ALWAYS_COMB,
	"always_ff":   TOKEN_ALWAYS_FF,
	"begin":       TOKEN_BEGIN,
	"end":         TOKEN_END,
	"if":          TOKEN_IF,
	"else":        TOKEN_ELSE,
	"case":        TOKEN_CASE,
	"endcase":     TOKEN_ENDCASE,
	"default":     TOKEN_DEFAULT,
	"posedge":     TOKEN_POSEDGE,
	"negedge":     TOKEN_NEGEDGE,
}

// Token represents a single scanned unit from the HDL source.
type Token struct {
	Type  TokenType
	Value string // raw text of the token as it appeared in source
	Line  int    // line number (1-indexed)
	Col   int    // column number (1-indexed)
}
