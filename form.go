package apick

import (
	"bytes"
	"errors"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"reflect"
	"sort"
	"strings"
)

// File 은 파일 항목이다. / File is a file form part.
type File struct {
	Name        string
	Content     []byte
	ContentType string
}

// Params 는 요청 값이다. 이름은 REST 파라미터 이름 그대로 쓴다.
// Params are request values, keyed by the REST parameter names.
type Params map[string]any

type field struct {
	name string
	text string
	file *File
}

var errInvalidField = errors.New("apick: invalid form field path")

const maxFieldDepth = 12

func asFile(value any) *File {
	switch v := value.(type) {
	case File:
		return &v
	case *File:
		return v
	case []byte:
		return &File{Name: "file", Content: v}
	}
	return nil
}

func typeName(rv reflect.Value) string {
	if !rv.IsValid() {
		return "null"
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		return "array"
	case reflect.Map:
		return "object"
	case reflect.Bool:
		return "boolean"
	case reflect.Ptr, reflect.Interface:
		if rv.IsNil() {
			return "null"
		}
	}
	return "number"
}

func textOf(rv reflect.Value) string {
	if !rv.IsValid() {
		return ""
	}
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface:
		if rv.IsNil() {
			return ""
		}
		return textOf(rv.Elem())
	case reflect.Bool:
		if rv.Bool() {
			return "true"
		}
		return "false"
	case reflect.String:
		return rv.String()
	}
	return fmt.Sprint(rv.Interface())
}

func isNilValue(rv reflect.Value) bool {
	if !rv.IsValid() {
		return true
	}
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Slice:
		return rv.IsNil()
	}
	return false
}

func pathName(parts []string) string {
	return parts[0] + strings.Join(wrapParts(parts[1:]), "")
}

func wrapParts(parts []string) []string {
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = "[" + p + "]"
	}
	return out
}

func badPath(parts []string) bool {
	if len(parts) > maxFieldDepth {
		return true
	}
	for _, p := range parts {
		if p == "__proto__" || p == "prototype" || p == "constructor" || strings.ContainsAny(p, "[]") {
			return true
		}
	}
	return false
}

// flatten 은 요청 값을 (이름, 값) 목록으로 펼친다. 중첩 값은 a[b][0] 형태의 개별 항목이다.
func flatten(payload map[string]any, endpoint string) ([]field, error) {
	typed := endpoint == "/rest/json_to_excel"
	var fields []field

	var visit func(value any, parts []string) error
	visit = func(value any, parts []string) error {
		if badPath(parts) {
			return errInvalidField
		}
		name := pathName(parts)
		cell := typed && parts[0] == "data_list"
		rv := reflect.ValueOf(value)
		if isNilValue(rv) && !cell {
			return nil
		}
		if f := asFile(value); f != nil {
			fields = append(fields, field{name: name, file: f})
			return nil
		}
		for rv.IsValid() && (rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface) && !rv.IsNil() {
			rv = rv.Elem()
		}
		typeLabel := "__apick_type" + strings.Join(wrapParts(parts), "")
		switch rv.Kind() {
		case reflect.Map, reflect.Slice, reflect.Array:
			if rv.Len() > 0 {
				if cell {
					fields = append(fields, field{name: typeLabel, text: typeName(rv)})
				}
				if rv.Kind() == reflect.Map {
					keys := rv.MapKeys()
					sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i].Interface()) < fmt.Sprint(keys[j].Interface()) })
					for _, key := range keys {
						if err := visit(rv.MapIndex(key).Interface(), append(append([]string{}, parts...), fmt.Sprint(key.Interface()))); err != nil {
							return err
						}
					}
					return nil
				}
				for i := 0; i < rv.Len(); i++ {
					if err := visit(rv.Index(i).Interface(), append(append([]string{}, parts...), fmt.Sprint(i))); err != nil {
						return err
					}
				}
				return nil
			}
			if !cell {
				return nil
			}
		}
		if cell && rv.Kind() != reflect.String {
			fields = append(fields, field{name: typeLabel, text: typeName(rv)})
		}
		fields = append(fields, field{name: name, text: textOf(rv)})
		return nil
	}

	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := visit(payload[key], []string{key}); err != nil {
			return nil, err
		}
	}
	return fields, nil
}

var quoteReplacer = strings.NewReplacer("\r", "", "\n", "", `"`, "%22")

// encodeMultipart 는 항목을 multipart/form-data 본문으로 만든다. 돌려주는 값은 본문과 Content-Type 이다.
func encodeMultipart(fields []field) ([]byte, string, error) {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	for _, f := range fields {
		header := make(textproto.MIMEHeader)
		if f.file != nil {
			contentType := f.file.ContentType
			if contentType == "" {
				contentType = "application/octet-stream"
			}
			header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, quoteReplacer.Replace(f.name), quoteReplacer.Replace(f.file.Name)))
			header.Set("Content-Type", quoteReplacer.Replace(contentType))
			part, err := writer.CreatePart(header)
			if err != nil {
				return nil, "", err
			}
			if _, err := part.Write(f.file.Content); err != nil {
				return nil, "", err
			}
			continue
		}
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"`, quoteReplacer.Replace(f.name)))
		part, err := writer.CreatePart(header)
		if err != nil {
			return nil, "", err
		}
		if _, err := part.Write([]byte(f.text)); err != nil {
			return nil, "", err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return buffer.Bytes(), writer.FormDataContentType(), nil
}
