package gospec

import "go/ast"

// Diagnostic describes a bounded inference failure. Operation is empty only
// when no method and path can be associated with the source.
type Diagnostic struct {
	Code, Source, Message               string
	Severity, Operation, Recommendation string
}

func diagnostic(code, source, message, operation string) Diagnostic {
	d := Diagnostic{Code: code, Source: source, Message: message, Operation: operation, Severity: "warning", Recommendation: "Inspect this source with gospec explain and compare with a live HTTP example."}
	switch code {
	case "LOAD":
		d.Recommendation = "Resolve the package error with the same module, build tags and target platform, then retry."
	case "EMPTY", "DYNAMIC_ROUTE", "HOST", "MOUNT", "HANDLER":
		d.Recommendation = "Check the selected packages and registration arguments. Add a symbol adapter or compare a trusted runtime inventory."
	case "LIMIT":
		d.Recommendation = "Narrow the package set or increase the specific traversal limit. Treat the output as partial."
	case "SECURITY", "MIDDLEWARE":
		d.Recommendation = "Review the middleware chain, supply an explicit credential rule and verify unauthorized requests."
	case "WIRE_NULL":
		d.Recommendation = "Initialize the field on every response path or admit null in the response policy."
	case "CUSTOM_CODEC", "XML_MAPPING", "TYPE", "VALIDATION", "PARAMETER", "MEDIA":
		d.Recommendation = "Specify the wire representation with a reviewed rule and add positive and negative examples."
	case "IDENTITY", "DUPLICATE_FIELD":
		d.Severity = "error"
		d.Recommendation = "Assign distinct names or remove the conflicting identity mapping."
	case "PLUGIN":
		d.Severity = "error"
		d.Recommendation = "Correct the named callback before generating the document."
	case "ADAPTER":
		d.Severity = "error"
		d.Recommendation = "Check zero-based argument positions after the receiver and expanded variadic arguments."
	}
	return d
}
func (f *frame) warn(code string, n ast.Node, msg string) {
	var operation string
	if f.op != nil {
		operation = f.op.method + " " + f.op.path
	}
	f.issues = append(f.issues, diagnostic(code, f.location(n.Pos()), msg, operation))
}
