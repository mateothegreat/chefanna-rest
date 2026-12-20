package config

import (
	"errors"
	"testing"
)

type MissingTestStruct struct {
	ReqStr string `yaml:"reqStr"`
	ReqInt int    `yaml:"reqInt"`
	OptStr string `yaml:"optStr" required:"false"`
	Nested struct {
		Inside string `yaml:"inside"`
	} `yaml:"nested"`
	OptNested struct {
		Inside string `yaml:"inside"`
	} `yaml:"optNested" required:"false"`
	OptNestedReq struct {
		Inside string `yaml:"inside" required:"true"`
	} `yaml:"optNestedReq" required:"false"`
}

func TestMissingProperties(t *testing.T) {
	tests := []struct {
		name    string
		input   MissingTestStruct
		want    []string
		wantErr bool
	}{
		{
			name:  "all missing",
			input: MissingTestStruct{},
			want: []string{
				"reqStr", "reqInt", "nested", "nested.inside", "optNestedReq.inside",
			},
		},
		{
			name: "partial",
			input: MissingTestStruct{
				ReqStr: "a",
				Nested: struct {
					Inside string `yaml:"inside"`
				}{Inside: "b"},
			},
			want: []string{"reqInt", "optNestedReq.inside"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			missing, err := MissingProperties(&tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("MissingProperties() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// just check lengths for now
			// To be robust, let's compare as sets
			gotMap := make(map[string]bool)
			for _, m := range missing {
				gotMap[m] = true
			}
			for _, w := range tt.want {
				if !gotMap[w] {
					t.Errorf("missing property %q not reported. got: %v", w, missing)
				}
			}
			for _, m := range missing {
				found := false
				for _, w := range tt.want {
					if w == m {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("unexpected missing property %q", m)
				}
			}
		})
	}
}

func TestValidationErrors(t *testing.T) {
	err := &ValidationError{Environment: "dev", Fields: []string{"a", "b"}}
	var target *ValidationError
	if !errors.As(err, &target) {
		t.Errorf("expected ValidationError")
	}
}
