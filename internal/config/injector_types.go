package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed injector_types_model2568d.json
var injectorTypesJSON []byte
var injectorNames = sync.OnceValue(func() map[int]string {
	var catalogue struct {
		Choices []struct {
			Code int    `json:"code"`
			Name string `json:"name"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(injectorTypesJSON, &catalogue); err != nil {
		panic(err)
	}
	names := map[int]string{}
	for _, choice := range catalogue.Choices {
		names[choice.Code] = choice.Name
	}
	return names
})

// InjectorTypeName resolves the actual software type in record148, element1.
// The host-only NomeIniettore string is not evidence of the installed type.
// Resolving a name does not establish that a preset can safely be applied.
func InjectorTypeName(code int) string {
	if name, ok := injectorNames()[code]; ok {
		return name
	}
	return fmt.Sprintf("Type %d", code)
}
