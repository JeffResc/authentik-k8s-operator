// Package template handles rendering of Kubernetes secret data from Go templates.
package template

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"text/template"
	"text/template/parse"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	// maxRenderedBytes caps the rendered output, the total size of the strings
	// that the expanding builtins produce in one execution, and the total size of
	// the decoded values. 1 MiB is also the Kubernetes Secret size limit.
	maxRenderedBytes = 1 << 20
	// maxTemplateBytes caps the template before it is parsed. The CRDs have the same limit.
	maxTemplateBytes = 64 << 10
	// maxSecretKeys caps the number of keys in the rendered YAML.
	maxSecretKeys = 1024
	// maxYAMLSeparators caps the characters that can start a YAML node, and with
	// them the memory that the YAML parser uses.
	maxYAMLSeparators = 32 << 10
	// renderTimeout caps the wall-clock time of one template execution.
	renderTimeout = time.Second
	// guardFunc is the function that execute injects at the start of every
	// list in the parse tree to enforce renderTimeout.
	guardFunc = "_renderGuard"
	// maxFormatWidth is the largest width or precision that fmt accepts.
	maxFormatWidth = 1e6
)

var (
	errTemplateLimit = fmt.Errorf("template exceeds %d bytes", maxTemplateBytes)
	errRecursion     = errors.New("a template must not call itself")
	errOutputLimit   = fmt.Errorf("rendered output exceeds %d bytes", maxRenderedBytes)
	errValueLimit    = fmt.Errorf("total size of template values exceeds %d bytes", maxRenderedBytes)
	errDeadline      = fmt.Errorf("template execution exceeded %s deadline", renderTimeout)
	errKeyLimit      = fmt.Errorf("rendered YAML exceeds %d keys", maxSecretKeys)
	errYAMLLimit     = fmt.Errorf("rendered YAML exceeds %d separators", maxYAMLSeparators)
	errSecretLimit   = fmt.Errorf("total size of secret values exceeds %d bytes", maxRenderedBytes)
)

// SecretData contains the data available for secret templates
type SecretData struct {
	// ClientID is the OAuth2 client ID
	ClientID string
	// ClientSecret is the OAuth2 client secret
	ClientSecret string
	// IssuerURL is the OIDC issuer URL
	IssuerURL string
	// AuthURL is the OIDC authorization endpoint
	AuthURL string
	// TokenURL is the OIDC token endpoint
	TokenURL string
	// UserInfoURL is the OIDC userinfo endpoint
	UserInfoURL string
	// LogoutURL is the OIDC end session endpoint
	LogoutURL string
	// JWKSURL is the OIDC JWKS endpoint
	JWKSURL string
	// ProviderInfoURL is the .well-known/openid-configuration URL
	ProviderInfoURL string
	// Slug is the application slug
	Slug string
	// Name is the application display name
	Name string
}

// DefaultTemplate is the default secret template
const DefaultTemplate = `client-id: {{ .ClientID }}
client-secret: {{ .ClientSecret }}
issuer-url: {{ .IssuerURL }}
authorization-url: {{ .AuthURL }}
token-url: {{ .TokenURL }}
userinfo-url: {{ .UserInfoURL }}`

// RenderSecretData renders a template string with the given secret data
// Returns a map of key-value pairs for the secret data
func RenderSecretData(templateStr string, data SecretData) (map[string][]byte, error) {
	if templateStr == "" {
		templateStr = DefaultTemplate
	}

	out, err := execute(templateStr, data)
	if err != nil {
		return nil, err
	}

	return decodeSecretData(out)
}

// decodeSecretData parses rendered YAML key: value pairs with bounded memory.
// The decoder compares every pair of keys and copies the target of every alias,
// so decodeSecretData checks the parsed nodes before it decodes them.
func decodeSecretData(rendered []byte) (map[string][]byte, error) {
	if countSeparators(rendered) > maxYAMLSeparators {
		return nil, errYAMLLimit
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(rendered, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse rendered template as YAML: %w", err)
	}
	if doc.Kind == yaml.DocumentNode && doc.Content[0].Kind == yaml.MappingNode {
		if err := checkSecretNodes(doc.Content[0].Content); err != nil {
			return nil, err
		}
	}

	var parsed map[string]string
	if err := doc.Decode(&parsed); err != nil {
		return nil, fmt.Errorf("failed to parse rendered template as YAML: %w", err)
	}

	result := make(map[string][]byte, len(parsed))
	for k, v := range parsed {
		result[k] = []byte(v)
	}
	return result, nil
}

// checkSecretNodes checks the alternating key and value nodes of a YAML mapping.
func checkSecretNodes(nodes []*yaml.Node) error {
	if len(nodes)/2 > maxSecretKeys {
		return errKeyLimit
	}
	total := 0
	for i, n := range nodes {
		if n.Kind == yaml.AliasNode {
			n = n.Alias
		}
		if n.Kind != yaml.ScalarNode {
			return fmt.Errorf("failed to parse rendered template as YAML: line %d: keys and values must be strings", nodes[i].Line)
		}
		if i%2 == 1 {
			total += len(n.Value)
		}
	}
	if total > maxRenderedBytes {
		return errSecretLimit
	}
	return nil
}

// countSeparators returns an upper bound on the number of YAML nodes in b. In
// addition to the first node, every node follows one of these characters.
func countSeparators(b []byte) int {
	count := 0
	for i, c := range b {
		switch c {
		case '\n', '\r', ',', ':', '[', '{':
			count++
		case '-', '?':
			// These start a node only in front of white space.
			if i+1 == len(b) || strings.IndexByte(" \t\r\n", b[i+1]) >= 0 {
				count++
			}
		}
	}
	return count
}

// ValidateTemplate validates that a template string is valid
func ValidateTemplate(templateStr string) error {
	if templateStr == "" {
		return nil // Empty template uses default
	}

	if _, err := parseTemplate(templateStr, nil); err != nil {
		return fmt.Errorf("invalid template: %w", err)
	}

	return nil
}

// parseTemplate parses templateStr and rejects a template that is too long or calls itself.
func parseTemplate(templateStr string, funcs template.FuncMap) (*template.Template, error) {
	if len(templateStr) > maxTemplateBytes {
		return nil, errTemplateLimit
	}
	tmpl, err := template.New("secret").Option("missingkey=error").Funcs(funcs).Parse(templateStr)
	if err != nil {
		return nil, err
	}
	if callsItself(tmpl) {
		return nil, errRecursion
	}
	return tmpl, nil
}

// callsItself reports whether a template calls itself, directly or through other
// templates. text/template permits 100,000 nested calls, and the stack for them
// can use more memory than the operator has.
func callsItself(tmpl *template.Template) bool {
	calls := map[string][]string{}
	for _, t := range tmpl.Templates() {
		if t.Tree == nil {
			continue
		}
		walkLists(t.Root, func(list *parse.ListNode) {
			for _, n := range list.Nodes {
				if call, ok := n.(*parse.TemplateNode); ok {
					calls[t.Name()] = append(calls[t.Name()], call.Name)
				}
			}
		})
	}

	finished := map[string]bool{} // false while the calls of a template are followed
	var inCycle func(name string) bool
	inCycle = func(name string) bool {
		if done, visited := finished[name]; visited {
			return !done
		}
		finished[name] = false
		if slices.ContainsFunc(calls[name], inCycle) {
			return true
		}
		finished[name] = true
		return false
	}
	for name := range calls {
		if inCycle(name) {
			return true
		}
	}
	return false
}

// execute parses and runs templateStr with bounded output, memory, and time.
//
// text/template has no context support, so the deadline is enforced inside
// the template: a guard call is injected at the start of every list in the
// parse tree. Unbounded work needs a loop (range) or repeated template calls,
// and each iteration or call runs a list, so the guard runs before each one.
// The builtins that can make a string larger than their input are replaced
// with versions that share one budget, because values held in variables never
// reach the output writer. They also check the deadline, because one list can
// contain many calls.
func execute(templateStr string, data any) ([]byte, error) {
	b := &budget{}
	tmpl, err := parseTemplate(templateStr, limitedFuncs(b))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	for _, t := range tmpl.Templates() {
		if t.Tree == nil {
			continue
		}
		walkLists(t.Root, addGuard)
	}

	w := &limitedWriter{}
	b.deadline = time.Now().Add(renderTimeout)
	if err := tmpl.Execute(w, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}
	return w.buf.Bytes(), nil
}

// budget limits the time and the total size of the function results of one execution.
type budget struct {
	deadline time.Time
	produced int
}

func (b *budget) checkDeadline() error {
	if time.Now().After(b.deadline) {
		return errDeadline
	}
	return nil
}

// charge subtracts a function result from the budget.
func (b *budget) charge(s string) (string, error) {
	b.produced += len(s)
	if b.produced > maxRenderedBytes {
		return "", errValueLimit
	}
	return s, nil
}

// limitedWriter buffers output and fails once it would exceed maxRenderedBytes.
type limitedWriter struct {
	buf bytes.Buffer
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > maxRenderedBytes {
		return 0, errOutputLimit
	}
	return w.buf.Write(p)
}

// walkLists calls visit for every list nested in list, and then for list itself.
func walkLists(list *parse.ListNode, visit func(*parse.ListNode)) {
	if list == nil {
		return
	}
	for _, n := range list.Nodes {
		switch n := n.(type) {
		case *parse.IfNode:
			walkLists(n.List, visit)
			walkLists(n.ElseList, visit)
		case *parse.RangeNode:
			walkLists(n.List, visit)
			walkLists(n.ElseList, visit)
		case *parse.WithNode:
			walkLists(n.List, visit)
			walkLists(n.ElseList, visit)
		}
	}
	visit(list)
}

// addGuard prepends a guardFunc call to list.
func addGuard(list *parse.ListNode) {
	guard := &parse.ActionNode{
		NodeType: parse.NodeAction,
		Pos:      list.Pos,
		Pipe: &parse.PipeNode{
			NodeType: parse.NodePipe,
			Pos:      list.Pos,
			Cmds: []*parse.CommandNode{{
				NodeType: parse.NodeCommand,
				Pos:      list.Pos,
				Args:     []parse.Node{parse.NewIdentifier(guardFunc).SetPos(list.Pos)},
			}},
		},
	}
	list.Nodes = append([]parse.Node{guard}, list.Nodes...)
}

// limitedFuncs returns the deadline guard and size-limited replacements for
// the builtins that can produce a string larger than their input.
func limitedFuncs(b *budget) template.FuncMap {
	return template.FuncMap{
		guardFunc: func() (string, error) {
			return "", b.checkDeadline()
		},
		"print":    limitArgs(b, fmt.Sprint),
		"println":  limitArgs(b, fmt.Sprintln),
		"html":     limitArgs(b, template.HTMLEscaper),
		"js":       limitArgs(b, template.JSEscaper),
		"urlquery": limitArgs(b, template.URLQueryEscaper),
		"printf": func(format string, args ...any) (string, error) {
			if err := b.checkDeadline(); err != nil {
				return "", err
			}
			total, largest, err := argSizes(args)
			if err != nil {
				return "", err
			}
			// Each verb prints at most one argument plus its padding, and
			// unused arguments are printed once in the %!(EXTRA ...) suffix.
			verbs, padding := scanFormat(format)
			if len(format)+padding+verbs*largest+total > maxRenderedBytes {
				return "", errValueLimit
			}
			return b.charge(fmt.Sprintf(format, args...))
		},
	}
}

// limitArgs wraps f so that it rejects inputs above maxRenderedBytes and charges
// its results to the budget.
func limitArgs(b *budget, f func(...any) string) func(...any) (string, error) {
	return func(args ...any) (string, error) {
		if err := b.checkDeadline(); err != nil {
			return "", err
		}
		if _, _, err := argSizes(args); err != nil {
			return "", err
		}
		return b.charge(f(args...))
	}
}

// argSizes returns the total and the largest printed size of args.
func argSizes(args []any) (total, largest int, err error) {
	for _, a := range args {
		n := len(fmt.Sprint(a))
		total += n
		largest = max(largest, n)
		if total > maxRenderedBytes {
			return 0, 0, errValueLimit
		}
	}
	return total, largest, nil
}

// scanFormat returns the number of verbs in format and an upper bound on the
// padding that their width and precision fields can add.
func scanFormat(format string) (verbs, padding int) {
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		num := 0
		for i++; i < len(format) && strings.IndexByte("+-# .*[]0123456789", format[i]) >= 0; i++ {
			c := format[i]
			switch {
			case c >= '0' && c <= '9':
				num = min(num*10+int(c-'0'), maxFormatWidth)
			case c == '*':
				padding += maxFormatWidth
			default:
				padding += num
				num = 0
			}
		}
		padding += num
		if i < len(format) && format[i] != '%' {
			verbs++
		}
	}
	return verbs, padding
}
