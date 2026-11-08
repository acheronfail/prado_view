// Code generated from the researched Resources.dll file-format data. DO NOT EDIT.
package config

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
