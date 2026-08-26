package rules

import (
	"fmt"
	"strings"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-014

// ModalVerb flags modal verbs outside the approved set. ASD-STE100 approves
// "can", "may", and "must" with specific meanings. Other modals are errors.
type ModalVerb struct{}

// unapprovedModals maps a banned modal to the approved replacement.
var unapprovedModals = map[string]string{
	"shall": "must", "should": "must", "would": "will",
	"might": "may", "could": "can", "ought": "must",
}

// ID returns the rule identifier.
func (ModalVerb) ID() string { return "modal-verb" }

// Section returns the ASD-STE100 section the rule maps to.
func (ModalVerb) Section() string { return "3" }

// Description states what the rule checks.
func (ModalVerb) Description() string {
	return "Use only the approved modal verbs: can, may, must."
}

// Check examines every word. When the dictionary already marks the modal as
// unapproved, the approved-words rule reports it and this rule stays silent.
func (r ModalVerb) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for _, w := range s.Words {
			if replacement, bad := unapprovedModals[strings.ToLower(w.Text)]; bad {
				if env.Dict != nil {
					if e, known := env.Dict.Lookup(w.Text); known && !e.Approved {
						continue
					}
				}
				diags = append(diags, ste.Diagnostic{
					Rule:       r.ID(),
					Severity:   ste.SeverityError,
					Message:    fmt.Sprintf("modal verb %q is not approved", w.Text),
					Suggestion: fmt.Sprintf("use %q, or one of: can, may, must", replacement),
					Line:       w.Line,
					Column:     w.Column,
					Length:     len([]rune(w.Text)),
				})
			}
		}
	}
	return diags
}
