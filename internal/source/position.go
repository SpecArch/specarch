package source

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// TrimBOM is a file's text without a UTF-8 byte order mark at its start. An
// editor can write one. It says how the file is encoded and is no part of
// the text (ADR-177).
func TrimBOM(data []byte) []byte {
	return bytes.TrimLeft(data, "\ufeff")
}

// OffsetOf is the byte offset in data of a line and a column counted in
// characters, both from 1, as Parse gives them: a byte order mark at the
// start of data is passed over and not counted.
func OffsetOf(data []byte, line, column int) (int, bool) {
	at := len(data) - len(TrimBOM(data))
	for l := 1; l < line; l++ {
		i := bytes.IndexByte(data[at:], '\n')
		if i < 0 {
			return 0, false
		}
		at += i + 1
	}
	for c := 1; c < column; c++ {
		if at >= len(data) || data[at] == '\n' {
			return 0, false
		}
		_, size := utf8.DecodeRune(data[at:])
		at += size
	}
	return at, at < len(data)
}

// TokenAt is the scalar that starts the text: a double-quoted one with its
// escapes, a single-quoted one with its doubled quotes, or a plain one up
// to the space, comment, colon or flow indicator that ends it.
func TokenAt(text []byte) string {
	if len(text) == 0 {
		return ""
	}
	switch text[0] {
	case '"':
		for i := 1; i < len(text); i++ {
			switch text[i] {
			case '\\':
				i++
			case '"':
				return string(text[:i+1])
			case '\n':
				return ""
			}
		}
		return ""
	case '\'':
		for i := 1; i < len(text); i++ {
			if text[i] == '\'' {
				if i+1 < len(text) && text[i+1] == '\'' {
					i++
					continue
				}
				return string(text[:i+1])
			}
			if text[i] == '\n' {
				return ""
			}
		}
		return ""
	}
	end := len(text)
	for i, b := range text {
		if b == '\n' || b == '\r' || b == ',' || b == '}' || b == ']' || b == ' ' && i+1 < len(text) && text[i+1] == '#' || b == ':' && (i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t' || text[i+1] == '\r' || text[i+1] == '\n') {
			end = i
			break
		}
	}
	return strings.TrimRight(string(text[:end]), " \t")
}
