// Code generated from the researched Resources.dll file-format data. DO NOT EDIT.
package config

import (
	"encoding/json"
	"fmt"
)

// This is the release's file obfuscation key, not an ECU authentication secret.
// Embedding the format data keeps exported files independent of an AEB install.
var compatibleFileKey = [...]byte{65, 69, 66, 88, 65, 69, 66, 48, 48, 53}

// EncodeDocument writes the complete ordered INI in AEB's encrypted file format.
func EncodeDocument(doc Document) ([]byte, error) {
	plain, err := doc.MarshalINI()
	if err != nil {
		return nil, err
	}
	return Encode(plain, compatibleFileKey[:])
}

// OpenDocument decodes and validates a complete file for the recovered profile.
func OpenDocument(data []byte) (Document, error) {
	plain, err := Decode(data, compatibleFileKey[:])
	if err != nil {
		return nil, err
	}
	doc, err := ParseDocument(plain)
	if err != nil {
		return nil, err
	}
	if _, err = doc.MarshalINI(); err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, s := range doc {
		for _, e := range s.Entries {
			values[s.Name+"."+e.Key] = e.Value
		}
	}
	if values["Generale.Centralina"] != "MODELLO_2568D" || values["Sez0000.Prt0000"] != "11.52" {
		return nil, fmt.Errorf("this ECU configuration profile is not supported yet")
	}
	var native nativeSchema
	if err = json.Unmarshal(nativeSchemaJSON, &native); err != nil {
		return nil, err
	}
	for _, f := range native.Fields {
		if _, ok := values[f.Section+"."+f.Key]; !ok {
			return nil, fmt.Errorf("incomplete ECU configuration")
		}
	}
	schema, err := loadComponentSchema()
	if err != nil {
		return nil, err
	}
	module := 0
	for _, s := range doc {
		if s.Name == "AutoCal_2" {
			module = 4
		}
	}
	for _, p := range schema.Profiles {
		if p.Module == module {
			for _, f := range p.Fields {
				if _, ok := values[f.Section+"."+f.Key]; !ok {
					return nil, fmt.Errorf("incomplete ECU configuration")
				}
			}
		}
	}
	return doc, nil
}
