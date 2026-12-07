package generation

import (
	"testing"

	"github.com/jlcoulter/momus/internal/fhir/model"
	"github.com/jlcoulter/momus/internal/fhir/registry"
)

// TestFirstTargetResourceTypeSkipsAbstract verifies that a Reference(Any) target
// (e.g. Provenance.target, whose targetProfile is the abstract Resource type)
// does not resolve to the abstract "Resource" type. Referencing "Resource/<id>"
// is rejected by servers (HAPI-0506: resource type unknown/not supported), so
// abstract target types must be skipped.
func TestFirstTargetResourceTypeSkipsAbstract(t *testing.T) {
	reg := registry.New()
	def := &model.ElementDefinition{
		Path: "Provenance.target",
		Types: []model.ElementType{{
			Code:          "Reference",
			TargetProfile: []string{"http://hl7.org/fhir/StructureDefinition/Resource"},
		}},
	}
	if got := firstTargetResourceType(def, reg); isAbstractResourceType(got) {
		t.Fatalf("firstTargetResourceType returned abstract type %q, want concrete or empty", got)
	}
}

// TestFirstTargetResourceTypePrefersConcrete verifies a concrete target profile
// is returned even when an abstract one is also listed.
func TestFirstTargetResourceTypePrefersConcrete(t *testing.T) {
	reg := registry.New()
	def := &model.ElementDefinition{
		Path: "Example.ref",
		Types: []model.ElementType{{
			Code: "Reference",
			TargetProfile: []string{
				"http://hl7.org/fhir/StructureDefinition/Resource",
				"http://hl7.org/fhir/StructureDefinition/Organization",
			},
		}},
	}
	if got := firstTargetResourceType(def, reg); got != "Organization" {
		t.Fatalf("firstTargetResourceType = %q, want Organization", got)
	}
}
