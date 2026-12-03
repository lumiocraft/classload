package scenario

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// cleanJSONErr turns encoding/json errors into the same plain style the YAML
// errors use: a line number and what was expected, with no Go type names.
func cleanJSONErr(data []byte, err error) string {
	line := func(off int64) int {
		if off > int64(len(data)) {
			off = int64(len(data))
		}
		if off < 0 {
			off = 0
		}
		return 1 + bytes.Count(data[:off], []byte("\n"))
	}
	var te *json.UnmarshalTypeError
	var se *json.SyntaxError
	switch {
	case errors.As(err, &te):
		field := te.Field
		if field == "" {
			field = "the value"
		}
		return fmt.Sprintf("line %d: %s must be %s, found %s", line(te.Offset), jsonPath(field), jsonKind(te.Type.String()), jsonFound(te.Value))
	case errors.As(err, &se):
		return fmt.Sprintf("line %d: not valid JSON (%s)", line(se.Offset), se.Error())
	case errors.Is(err, errEOF(err)):
		return "the file is empty"
	}
	msg := err.Error()
	if rest, ok := strings.CutPrefix(msg, "json: unknown field "); ok {
		return "field " + rest + " is not a known setting"
	}
	return strings.TrimPrefix(msg, "json: ")
}

// errEOF returns err itself when it is an end-of-input error, else a sentinel
// that never matches.
func errEOF(err error) error {
	if err != nil && err.Error() == "EOF" {
		return err
	}
	return errors.New("no match")
}

func jsonPath(f string) string {
	return "`" + strings.TrimPrefix(f, "Test.") + "`"
}

func jsonKind(goType string) string {
	switch {
	case strings.HasPrefix(goType, "int"), strings.HasPrefix(goType, "uint"), strings.HasPrefix(goType, "float"):
		return "a number"
	case goType == "string":
		return "text"
	case goType == "bool":
		return "true or false"
	case strings.HasPrefix(goType, "[]"):
		return "a list"
	case strings.HasPrefix(goType, "map["), strings.HasPrefix(goType, "struct"):
		return "an object"
	}
	return "a different type"
}

func jsonFound(v string) string {
	switch v {
	case "string":
		return "text"
	case "number":
		return "a number"
	case "bool":
		return "true or false"
	case "array":
		return "a list"
	case "object":
		return "an object"
	case "null":
		return "null"
	}
	return v
}
