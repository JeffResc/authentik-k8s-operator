package template

// SAMLSecretData contains the data available for SAML secret templates
type SAMLSecretData struct {
	// Metadata is the IdP SAML metadata XML
	Metadata string
	// Slug is the application slug
	Slug string
	// Name is the application display name
	Name string
}

// DefaultSAMLTemplate is the default secret template for SAML providers
const DefaultSAMLTemplate = `metadata: {{ .Metadata }}`

// RenderSAMLSecretData renders a template string with the given SAML secret data
func RenderSAMLSecretData(templateStr string, data SAMLSecretData) (map[string][]byte, error) {
	if templateStr == "" {
		templateStr = DefaultSAMLTemplate
	}

	out, err := execute(templateStr, data)
	if err != nil {
		return nil, err
	}

	return decodeSecretData(out)
}
