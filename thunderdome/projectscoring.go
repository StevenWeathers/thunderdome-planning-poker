package thunderdome

import (
	"errors"
	"math"
	"slices"
	"strings"
)

// The scoring models a project can rank its work items with
const (
	// ScoringRICE is reach × impact × confidence ÷ effort, confidence being a percentage
	ScoringRICE = "rice"
	// ScoringICE is impact × confidence × ease
	ScoringICE = "ice"
	// ScoringWSJF is (business value + time criticality + risk reduction) ÷ job size
	ScoringWSJF = "wsjf"
	// ScoringMoSCoW ranks a choice field: the first choice scores highest, the last lowest
	ScoringMoSCoW = "moscow"
	// ScoringCustom is the sum of number fields, each times its weight
	ScoringCustom = "custom"
)

// The inputs of the models, which each are a custom field of the project
const (
	ScoringInputReach           = "reach"
	ScoringInputImpact          = "impact"
	ScoringInputConfidence      = "confidence"
	ScoringInputEffort          = "effort"
	ScoringInputEase            = "ease"
	ScoringInputBusinessValue   = "businessValue"
	ScoringInputTimeCriticality = "timeCriticality"
	ScoringInputRiskReduction   = "riskReduction"
	ScoringInputJobSize         = "jobSize"
	ScoringInputPriority        = "priority"
	// ScoringInputWeighted is any of the fields of a custom model
	ScoringInputWeighted = "weighted"
)

const (
	// ScoringMaxInputs is the most fields a custom model weighs
	ScoringMaxInputs = 10
	// ScoringWeightLimit is the largest weight, either way, a field is given
	ScoringWeightLimit = 1000
	// ScoringScoreLimit is the largest score kept, either way, which keeps a product of large inputs storable
	ScoringScoreLimit = 1e15
)

var (
	// ErrScoringInvalid is returned for a model that is unknown, or whose inputs don't suit it
	ErrScoringInvalid = errors.New("SCORING_MODEL_INVALID")
	// ErrScoringFieldInUse is returned when a custom field a scoring model reads would be deleted
	ErrScoringFieldInUse = errors.New("SCORING_FIELD_IN_USE")
)

// ScoringModels lists the models, in the order they are offered
var ScoringModels = []string{ScoringRICE, ScoringICE, ScoringWSJF, ScoringMoSCoW, ScoringCustom}

// scoringRoles are the inputs each built in model needs, in the order they are shown
var scoringRoles = map[string][]string{
	ScoringRICE:   {ScoringInputReach, ScoringInputImpact, ScoringInputConfidence, ScoringInputEffort},
	ScoringICE:    {ScoringInputImpact, ScoringInputConfidence, ScoringInputEase},
	ScoringWSJF:   {ScoringInputBusinessValue, ScoringInputTimeCriticality, ScoringInputRiskReduction, ScoringInputJobSize},
	ScoringMoSCoW: {ScoringInputPriority},
}

// ScoringRoles gives the inputs a model needs, none for a custom model, whose inputs are as many as it is given
func ScoringRoles(model string) []string {
	return slices.Clone(scoringRoles[model])
}

// ScoringInput is a field a model reads, and what it counts for
type ScoringInput struct {
	// Role is what the field is for in the model, ScoringInputWeighted for the fields of a custom model
	Role    string `json:"role"`
	FieldID string `json:"fieldId"`
	// Name is the name of the field
	Name string `json:"name,omitempty"`
	// Weight is what a custom model multiplies the field by, 1 for the other models
	Weight float64 `json:"weight"`
	// Options are the choices of a choice field, those a MoSCoW model scores by their order
	Options []string `json:"options,omitempty"`
}

// ScoringModel is how a project scores its work items
type ScoringModel struct {
	Model  string          `json:"model"`
	Inputs []*ScoringInput `json:"inputs"`
}

// ScoringModelInput is what a project's model is set from. A field left out of Inputs for a role of the model is made,
// named by Names for the role, or by the role when there is no name.
type ScoringModelInput struct {
	Model  string          `json:"model"`
	Inputs []*ScoringInput `json:"inputs"`
	// Names are the names of the fields to make for the roles the inputs leave out, by role
	Names map[string]string `json:"names"`
	// Choices are the choices of the field made for a MoSCoW model, the first scoring highest
	Choices []string `json:"choices"`
}

// Normalize checks that the inputs suit the model, each of its roles having a field, no field being read twice
func (i *ScoringModelInput) Normalize() error {
	i.Model = strings.ToLower(strings.TrimSpace(i.Model))
	if !slices.Contains(ScoringModels, i.Model) {
		return ErrScoringInvalid
	}

	seen := make([]string, 0, len(i.Inputs))
	roles := make([]string, 0, len(i.Inputs))
	for _, input := range i.Inputs {
		if input == nil {
			return ErrScoringInvalid
		}
		input.FieldID = strings.ToLower(strings.TrimSpace(input.FieldID))
		input.Role = strings.TrimSpace(input.Role)
		input.Options, input.Name = nil, ""
		if !itemIDPattern.MatchString(input.FieldID) || slices.Contains(seen, input.FieldID) {
			return ErrScoringInvalid
		}
		seen = append(seen, input.FieldID)

		if i.Model == ScoringCustom {
			input.Role = ScoringInputWeighted
			if math.IsNaN(input.Weight) || math.Abs(input.Weight) > ScoringWeightLimit {
				return ErrScoringInvalid
			}

			continue
		}
		input.Weight = 1
		if !slices.Contains(scoringRoles[i.Model], input.Role) || slices.Contains(roles, input.Role) {
			return ErrScoringInvalid
		}
		roles = append(roles, input.Role)
	}

	if i.Model == ScoringCustom && (len(i.Inputs) == 0 || len(i.Inputs) > ScoringMaxInputs) {
		return ErrScoringInvalid
	}
	if len(i.Choices) > CustomFieldOptionsMax {
		return ErrScoringInvalid
	}

	return nil
}

// Complete says whether the model has a field for each input it needs, without which no item has a score
func (m *ScoringModel) Complete() bool {
	if m == nil {
		return false
	}
	if m.Model == ScoringCustom {
		return len(m.Inputs) > 0
	}
	roles := scoringRoles[m.Model]
	if len(roles) == 0 {
		return false
	}
	for _, role := range roles {
		if !slices.ContainsFunc(m.Inputs, func(in *ScoringInput) bool { return in.Role == role }) {
			return false
		}
	}

	return true
}

// Score works out an item's score from the values of its custom fields, by field ID. An item that lacks an input its
// model needs has no score, and neither has one whose divisor isn't above nothing. A custom model needs one of its
// fields at least, those left empty counting for nothing.
func (m *ScoringModel) Score(values map[string]any) (float64, bool) {
	if !m.Complete() {
		return 0, false
	}

	byRole := make(map[string]*ScoringInput, len(m.Inputs))
	for _, input := range m.Inputs {
		byRole[input.Role] = input
	}
	number := func(role string) (float64, bool) {
		input := byRole[role]
		if input == nil {
			return 0, false
		}
		n, ok := values[input.FieldID].(float64)

		return n, ok && !math.IsNaN(n) && !math.IsInf(n, 0)
	}

	var score float64
	switch m.Model {
	case ScoringRICE:
		reach, ok1 := number(ScoringInputReach)
		impact, ok2 := number(ScoringInputImpact)
		confidence, ok3 := number(ScoringInputConfidence)
		effort, ok4 := number(ScoringInputEffort)
		if !ok1 || !ok2 || !ok3 || !ok4 || effort <= 0 {
			return 0, false
		}
		score = reach * impact * (confidence / 100) / effort
	case ScoringICE:
		impact, ok1 := number(ScoringInputImpact)
		confidence, ok2 := number(ScoringInputConfidence)
		ease, ok3 := number(ScoringInputEase)
		if !ok1 || !ok2 || !ok3 {
			return 0, false
		}
		score = impact * confidence * ease
	case ScoringWSJF:
		value, ok1 := number(ScoringInputBusinessValue)
		time, ok2 := number(ScoringInputTimeCriticality)
		risk, ok3 := number(ScoringInputRiskReduction)
		size, ok4 := number(ScoringInputJobSize)
		if !ok1 || !ok2 || !ok3 || !ok4 || size <= 0 {
			return 0, false
		}
		score = (value + time + risk) / size
	case ScoringMoSCoW:
		input := byRole[ScoringInputPriority]
		choice, ok := values[input.FieldID].(string)
		position := slices.Index(input.Options, choice)
		if !ok || position < 0 {
			return 0, false
		}
		score = float64(len(input.Options) - position)
	case ScoringCustom:
		var scored bool
		for _, input := range m.Inputs {
			n, ok := values[input.FieldID].(float64)
			if ok && !math.IsNaN(n) && !math.IsInf(n, 0) {
				score, scored = score+n*input.Weight, true
			}
		}
		if !scored {
			return 0, false
		}
	}

	if math.IsNaN(score) || math.IsInf(score, 0) || math.Abs(score) > ScoringScoreLimit {
		return 0, false
	}

	// two places is all a score needs, and the same for every item makes equal scores equal
	return math.Round(score*100) / 100, true
}

// TemplateScoring is the model a template starts a project with. Its fields are described by name, so that they are
// found or made again in the project.
type TemplateScoring struct {
	Model  string                 `json:"model"`
	Inputs []TemplateScoringInput `json:"inputs"`
}

// TemplateScoringInput is a field a template's model reads
type TemplateScoringInput struct {
	Role   string  `json:"role"`
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
	// Options are the choices of a MoSCoW model's field
	Options []string `json:"options,omitempty"`
}
