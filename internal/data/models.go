package data

import "github.com/xeipuuv/gojsonschema"

type MessageType int

// TODO: this should be changed to more generic ones
// with support for contracts

/*
Generic structure

 built-ins
 type: room-update
 type: room-created
 type  room-deleted


 type: <CUSTOM>
 payload: json object
*/

const (
	JOIN_CHANNEL MessageType = iota
	NEW_MESSAGE
	LEAVE_CHANNEL
)

type Message struct {
	Id     string `json:"id"`
	RoomId string `json:"roomId"`
	Type   string `json:"type"`
	// Kind   MessageType    `json:"kind"`
	Data   map[string]any `json:"data"`
	Author string         `json:"author"`
	Path   string         `json:"path"`
}

type User struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// Example Schema
var textMessageSchema = `{
    "type": "object",
    "required": ["content","kind"],
    "properties": {
        "content":  { "type": "string", "minLength": 1 },
        "kind":   { "type": "integer", "minimum": 0, "maximum": 1 }
    },
    "additionalProperties": false
}`

type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

func NewErrorResponse(err string) ErrorResponse {
	return ErrorResponse{
		Success: false,
		Error:   err,
	}
}

func NewOkResponse() ErrorResponse {
	return ErrorResponse{
		Success: true,
		Error:   "",
	}
}

type JSONSchemaString string

type Contract struct {
	Id      string `json:"id"`
	ForType string `json:"forType"`
	Schema  string `json:"schema"`
}

func (c *Contract) Validate(data any) []string {
	schemaLoader := gojsonschema.NewStringLoader(string(c.Schema))

	dataLoader := gojsonschema.NewGoLoader(data)

	result, err := gojsonschema.Validate(schemaLoader, dataLoader)
	if err != nil {
		return []string{"schema error: " + err.Error()}
	}

	if result.Valid() {
		return nil
	}

	var errs []string
	for _, desc := range result.Errors() {
		errs = append(errs, desc.String())
	}
	return errs
}
