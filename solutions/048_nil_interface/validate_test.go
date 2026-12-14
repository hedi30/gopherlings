package validate

import "testing"

func TestValid(t *testing.T) {
	if err := Validate("ada", 36); err != nil {
		t.Errorf("Validate(\"ada\", 36) = %v (type %T), want a nil error. "+
			"An interface holding a nil pointer is not a nil interface!", err, err)
	}
}

func TestInvalid(t *testing.T) {
	tests := []struct {
		name  string
		age   int
		field string
	}{
		{"", 36, "name"},
		{"ada", -1, "age"},
		{"ada", 200, "age"},
	}
	for _, tt := range tests {
		err := Validate(tt.name, tt.age)
		fe, ok := err.(*FieldError)
		if !ok || fe == nil || fe.Field != tt.field {
			t.Errorf("Validate(%q, %d) = %v, want a *FieldError for %q", tt.name, tt.age, err, tt.field)
		}
	}
}
