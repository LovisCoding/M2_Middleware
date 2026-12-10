package taxonomy

import (
	"errors"
	"middleware/notifier/internal/models"
	"testing"
)

func TestValidate(t *testing.T) {
	tags, categories = nil, nil

	if err := Validate(nil, nil); err != nil {
		t.Fatalf("an empty filter is always valid, got %v", err)
	}
	if err := Validate([]string{"ai"}, nil); !errors.Is(err, models.ErrServiceUnavailable) {
		t.Fatalf("unknown taxonomy must give ErrServiceUnavailable, got %v", err)
	}

	if err := Replace([]byte(`{"tags": ["AI", "security"], "categories": ["news"]}`)); err != nil {
		t.Fatal(err)
	}
	if err := Validate([]string{"ai", "security"}, []string{"news"}); err != nil {
		t.Fatalf("known values must be accepted, got %v", err)
	}
	if err := Validate([]string{"cooking"}, nil); !errors.Is(err, models.ErrUnprocessableEntity) {
		t.Fatalf("unknown tag must give ErrUnprocessableEntity, got %v", err)
	}
	if err := Validate(nil, []string{"release"}); !errors.Is(err, models.ErrUnprocessableEntity) {
		t.Fatalf("unknown category must give ErrUnprocessableEntity, got %v", err)
	}

	// a new list replaces the old one
	if err := Replace([]byte(`{"tags": ["cloud"], "categories": ["news"]}`)); err != nil {
		t.Fatal(err)
	}
	if err := Validate([]string{"ai"}, nil); !errors.Is(err, models.ErrUnprocessableEntity) {
		t.Fatalf("a removed tag must not be accepted anymore, got %v", err)
	}

	// an invalid value is refused and the previous list is kept
	if err := Replace([]byte(`not json`)); err == nil {
		t.Fatal("invalid JSON must be refused")
	}
	if err := Validate([]string{"cloud"}, nil); err != nil {
		t.Fatalf("previous list must be kept, got %v", err)
	}
}
