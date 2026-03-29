package output

const (
	jsonSchemaName    = "hgx"
	jsonSchemaVersion = "v1"
)

type jsonSchemaInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func schemaInfo() jsonSchemaInfo {
	return jsonSchemaInfo{
		Name:    jsonSchemaName,
		Version: jsonSchemaVersion,
	}
}
