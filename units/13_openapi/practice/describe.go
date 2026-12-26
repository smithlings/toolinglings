package main

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

type object = map[string]any

// describe writes the OpenAPI file from the types in types.go. Other languages
// have libraries for this. You do not have to change anything here.
func describe() string {
	schemas := object{}
	for _, t := range []reflect.Type{reflect.TypeFor[Tool](), reflect.TypeFor[NewLoan](), reflect.TypeFor[Loan]()} {
		schemas[t.Name()] = schema(t)
	}
	body := func(s object) object { return object{"application/json": object{"schema": s}} }
	ref := func(name string) object { return object{"$ref": "#/components/schemas/" + name} }
	doc := object{
		"openapi": "3.1.0",
		"info":    object{"title": "Tool library", "version": "1.4.0"},
		"paths": object{
			"/tools": object{"get": object{
				"summary":   "All tools",
				"responses": object{"200": object{"description": "All tools", "content": body(object{"type": "array", "items": ref("Tool")})}},
			}},
			"/loans": object{"post": object{
				"summary":     "Borrow a tool",
				"requestBody": object{"required": true, "content": body(ref("NewLoan"))},
				"responses": object{
					"201": object{"description": "The tool is yours", "content": body(ref("Loan"))},
					"400": object{"description": "Something is missing in the request"},
					"409": object{"description": "Somebody else has the tool"},
				},
			}},
		},
		"components": object{"schemas": schemas},
	}
	text, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(text)
}

func schema(t reflect.Type) object {
	fields, required := object{}, []string{}
	for i := range t.NumField() {
		f := t.Field(i)
		name, options, _ := strings.Cut(f.Tag.Get("json"), ",")
		field := object{"type": map[reflect.Kind]string{reflect.Int: "integer", reflect.String: "string", reflect.Bool: "boolean"}[f.Type.Kind()]}
		for tag, word := range map[string]string{"min": "minimum", "max": "maximum"} {
			if n, err := strconv.Atoi(f.Tag.Get(tag)); err == nil {
				field[word] = n
			}
		}
		fields[name] = field
		if options != "omitempty" {
			required = append(required, name)
		}
	}
	return object{"type": "object", "properties": fields, "required": required}
}
