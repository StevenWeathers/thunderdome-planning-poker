package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSkillGapCoverage(t *testing.T) {
	tests := []struct {
		name              string
		holders, learners int
		want              string
	}{
		{"nobody", 0, 0, SkillGapNobody},
		{"learners only", 0, 3, SkillGapLearners},
		{"one holder", 1, 0, SkillGapOne},
		{"one holder with learners is still one", 1, 2, SkillGapOne},
		{"two holders", 2, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, SkillGapCoverage(tt.holders, tt.learners))
		})
	}
}
