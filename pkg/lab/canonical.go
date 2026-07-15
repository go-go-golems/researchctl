package lab

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const maxSafeInteger = float64(9007199254740991)

func CanonicalizeJSON(raw []byte) ([]byte, error) {
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("canonical JSON input is not valid UTF-8")
	}
	if err := validateSurrogateEscapes(raw); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	value, err := decodeCanonicalValue(dec, "$")
	if err != nil {
		return nil, err
	}
	if token, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("canonical JSON input contains trailing token %v", token)
		}
		return nil, fmt.Errorf("canonical JSON input contains invalid trailing content: %w", err)
	}
	var out bytes.Buffer
	if err := encodeCanonical(&out, value, "$"); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func CanonicalJSON(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal canonical JSON input: %w", err)
	}
	return CanonicalizeJSON(raw)
}

func ExecutionID(identity ExecutionIdentity) (string, []byte, error) {
	canonical, err := CanonicalJSON(identity)
	if err != nil {
		return "", nil, err
	}
	digest := sha256.New()
	_, _ = digest.Write([]byte(ExecutionIdentityScheme))
	_, _ = digest.Write([]byte{0})
	_, _ = digest.Write(canonical)
	return "sha256:" + hex.EncodeToString(digest.Sum(nil)), canonical, nil
}

func ContentDigestJSON(value any) (string, []byte, error) {
	canonical, err := CanonicalJSON(value)
	if err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(canonical)
	return "sha256:" + hex.EncodeToString(sum[:]), canonical, nil
}

func decodeCanonicalValue(dec *json.Decoder, path string) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("decode canonical JSON at %s: %w", path, err)
	}
	switch typed := token.(type) {
	case json.Delim:
		switch typed {
		case '{':
			result := map[string]any{}
			for dec.More() {
				keyToken, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("decode object key at %s: %w", path, err)
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, fmt.Errorf("object key at %s is not a string", path)
				}
				if _, exists := result[key]; exists {
					return nil, fmt.Errorf("duplicate object key %q at %s", key, path)
				}
				value, err := decodeCanonicalValue(dec, path+"."+key)
				if err != nil {
					return nil, err
				}
				result[key] = value
			}
			if end, err := dec.Token(); err != nil || end != json.Delim('}') {
				return nil, fmt.Errorf("unterminated object at %s", path)
			}
			return result, nil
		case '[':
			var result []any
			for index := 0; dec.More(); index++ {
				value, err := decodeCanonicalValue(dec, fmt.Sprintf("%s[%d]", path, index))
				if err != nil {
					return nil, err
				}
				result = append(result, value)
			}
			if end, err := dec.Token(); err != nil || end != json.Delim(']') {
				return nil, fmt.Errorf("unterminated array at %s", path)
			}
			return result, nil
		default:
			return nil, fmt.Errorf("unexpected delimiter %q at %s", typed, path)
		}
	case nil, bool, string, json.Number:
		return typed, nil
	default:
		return nil, fmt.Errorf("unsupported JSON token %T at %s", token, path)
	}
}

func encodeCanonical(out *bytes.Buffer, value any, path string) error {
	switch typed := value.(type) {
	case nil:
		out.WriteString("null")
	case bool:
		if typed {
			out.WriteString("true")
		} else {
			out.WriteString("false")
		}
	case string:
		if err := writeCanonicalString(out, typed, path); err != nil {
			return err
		}
	case json.Number:
		number, err := canonicalNumber(string(typed))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		out.WriteString(number)
	case []any:
		out.WriteByte('[')
		for index, item := range typed {
			if index > 0 {
				out.WriteByte(',')
			}
			if err := encodeCanonical(out, item, fmt.Sprintf("%s[%d]", path, index)); err != nil {
				return err
			}
		}
		out.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool { return compareUTF16(keys[i], keys[j]) < 0 })
		out.WriteByte('{')
		for index, key := range keys {
			if index > 0 {
				out.WriteByte(',')
			}
			if err := writeCanonicalString(out, key, path); err != nil {
				return err
			}
			out.WriteByte(':')
			if err := encodeCanonical(out, typed[key], path+"."+key); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	default:
		return fmt.Errorf("unsupported canonical JSON value %T at %s", value, path)
	}
	return nil
}

func writeCanonicalString(out *bytes.Buffer, value, path string) error {
	if !norm.NFC.IsNormalString(value) {
		return fmt.Errorf("%s: string is not NFC-normalized", path)
	}
	out.WriteByte('"')
	for _, r := range value {
		switch r {
		case '"', '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case '\b':
			out.WriteString(`\b`)
		case '\t':
			out.WriteString(`\t`)
		case '\n':
			out.WriteString(`\n`)
		case '\f':
			out.WriteString(`\f`)
		case '\r':
			out.WriteString(`\r`)
		default:
			if r < 0x20 {
				_, _ = fmt.Fprintf(out, `\u%04x`, r)
			} else {
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
	return nil
}

func canonicalNumber(raw string) (string, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return "", fmt.Errorf("invalid finite JSON number %q", raw)
	}
	if value == 0 {
		return "0", nil
	}
	if math.Trunc(value) == value && math.Abs(value) > maxSafeInteger {
		return "", fmt.Errorf("integer outside interoperable IEEE-754 range; encode it as a decimal string")
	}
	absolute := math.Abs(value)
	if absolute >= 1e-6 && absolute < 1e21 {
		return strconv.FormatFloat(value, 'f', -1, 64), nil
	}
	scientific := strconv.FormatFloat(value, 'e', -1, 64)
	parts := strings.Split(scientific, "e")
	exponent, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("normalize exponent %q: %w", scientific, err)
	}
	return fmt.Sprintf("%se%+d", parts[0], exponent), nil
}

func compareUTF16(left, right string) int {
	l, r := utf16.Encode([]rune(left)), utf16.Encode([]rune(right))
	for index := 0; index < len(l) && index < len(r); index++ {
		if l[index] < r[index] {
			return -1
		}
		if l[index] > r[index] {
			return 1
		}
	}
	if len(l) < len(r) {
		return -1
	}
	if len(l) > len(r) {
		return 1
	}
	return 0
}

func validateSurrogateEscapes(raw []byte) error {
	for index := 0; index < len(raw); index++ {
		if raw[index] != '"' {
			continue
		}
		index++
		for index < len(raw) && raw[index] != '"' {
			if raw[index] != '\\' {
				index++
				continue
			}
			index++
			if index >= len(raw) {
				return fmt.Errorf("unterminated JSON escape")
			}
			if raw[index] != 'u' {
				index++
				continue
			}
			if index+4 >= len(raw) {
				return fmt.Errorf("short Unicode escape")
			}
			code, err := strconv.ParseUint(string(raw[index+1:index+5]), 16, 16)
			if err != nil {
				return fmt.Errorf("invalid Unicode escape")
			}
			index += 5
			if code >= 0xD800 && code <= 0xDBFF {
				if index+5 >= len(raw) || raw[index] != '\\' || raw[index+1] != 'u' {
					return fmt.Errorf("string contains an unpaired surrogate")
				}
				low, err := strconv.ParseUint(string(raw[index+2:index+6]), 16, 16)
				if err != nil || low < 0xDC00 || low > 0xDFFF {
					return fmt.Errorf("string contains an unpaired surrogate")
				}
				index += 6
			} else if code >= 0xDC00 && code <= 0xDFFF {
				return fmt.Errorf("string contains an unpaired surrogate")
			}
		}
	}
	return nil
}
