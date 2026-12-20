package strategy

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// a role that Use misses would only show when its handlers are called
func TestUseSetsEveryRole(t *testing.T) {
	s := &Service{}
	s.Use(struct{ GoalDataSvc }{}, struct{ ObjectiveDataSvc }{}, struct{ InitiativeDataSvc }{})

	v := reflect.ValueOf(s).Elem()
	for _, field := range reflect.VisibleFields(v.Type()) {
		if !field.IsExported() && field.Type.Kind() == reflect.Interface {
			assert.False(t, v.FieldByIndex(field.Index).IsNil(), field.Name)
		}
	}
}
