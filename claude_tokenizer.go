package main

import (
	"bytes"
	"encoding/json"
)

// Project the two transcript objects onto the fields we use. Keep the
// original JSON for usage (including advisor iterations) and scalar values
// so encoding/json still handles flexible numbers, escapes and nulls.
func parseClaudeLine(line []byte, scratch *[]byte, row *claudeLine) error {
	s := codexJSONScanner{data: line}
	buf, ok := s.claudeObject((*scratch)[:0], false)
	s.skipSpace()
	if !ok || s.pos != len(line) {
		// Preserve encoding/json's diagnostics and escaped field names.
		return json.Unmarshal(line, row)
	}
	*scratch = buf
	if err := json.Unmarshal(buf, row); err != nil {
		*row = claudeLine{}
		return json.Unmarshal(line, row)
	}
	return nil
}

func (s *codexJSONScanner) claudeObject(dst []byte, message bool) ([]byte, bool) {
	if s.expect('{') != nil {
		return nil, false
	}
	dst = append(dst, '{')
	s.skipSpace()
	if s.consume('}') {
		return append(dst, '}'), true
	}
	for {
		key, err := s.readStringRaw()
		if err != nil || bytes.IndexByte(key, '\\') >= 0 || s.expect(':') != nil {
			return nil, false
		}
		s.skipSpace()
		name := key[1 : len(key)-1]
		nested := !message && bytes.EqualFold(name, []byte("message"))
		keep := nested || claudeField(name, message)
		if keep {
			if dst[len(dst)-1] != '{' {
				dst = append(dst, ',')
			}
			dst = append(dst, key...)
			dst = append(dst, ':')
		}
		if nested && s.peek() == '{' {
			var ok bool
			dst, ok = s.claudeObject(dst, true)
			if !ok {
				return nil, false
			}
		} else {
			start := s.pos
			if s.skipValue(0) != nil {
				return nil, false
			}
			if keep {
				dst = append(dst, s.data[start:s.pos]...)
			}
		}
		s.skipSpace()
		if s.consume('}') {
			return append(dst, '}'), true
		}
		if !s.consume(',') {
			return nil, false
		}
	}
}

func claudeField(key []byte, message bool) bool {
	if message {
		return bytes.EqualFold(key, []byte("id")) || bytes.EqualFold(key, []byte("model")) ||
			bytes.EqualFold(key, []byte("usage"))
	}
	return bytes.EqualFold(key, []byte("timestamp")) || bytes.EqualFold(key, []byte("sessionId")) ||
		bytes.EqualFold(key, []byte("requestId")) || bytes.EqualFold(key, []byte("cwd")) ||
		bytes.EqualFold(key, []byte("isSidechain")) || bytes.EqualFold(key, []byte("costUSD"))
}
