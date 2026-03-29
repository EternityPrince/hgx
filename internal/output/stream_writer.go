package output

import (
	"encoding/json"
)

type jsonStreamEnvelope struct {
	Schema jsonSchemaInfo `json:"schema"`
	Mode   string         `json:"mode"`
	Event  string         `json:"event"`
	Data   any            `json:"data,omitempty"`
}

func formatJSONStreamEvent(mode, event string, data any) ([]byte, error) {
	payload, err := json.Marshal(jsonStreamEnvelope{
		Schema: schemaInfo(),
		Mode:   mode,
		Event:  event,
		Data:   data,
	})
	if err != nil {
		return nil, err
	}

	return append(payload, '\n'), nil
}

func writeStreamPayload(target outputTarget, payload []byte) error {
	return writePayload(target, payload)
}
