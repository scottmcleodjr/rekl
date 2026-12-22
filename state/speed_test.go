package state_test

import (
	"testing"

	"github.com/scottmcleodjr/rekl/state"
)

func TestSpeed_Set(t *testing.T) {
	tests := []struct {
		name    string
		input   int
		want    int
		wantErr bool
	}{
		{name: "valid WPM", input: 15, want: 15, wantErr: false},
		{name: "minimum WPM", input: state.MinWPM, want: state.MinWPM, wantErr: false},
		{name: "maximum WPM", input: state.MaxWPM, want: state.MaxWPM, wantErr: false},
		{name: "below minimum", input: 1, want: state.InitialWPM, wantErr: true},
		{name: "above maximum", input: 150, want: state.InitialWPM, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := state.NewSpeed()
			err := s.Set(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("Set() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got := s.WPM(); got != tt.want {
				t.Errorf("WPM() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSpeed_Increment(t *testing.T) {
	s := state.NewSpeed()

	// Increment from initial to max
	for {
		startWPM := s.WPM()

		err := s.Increment()
		if err != nil {
			t.Fatalf("at %d WPM, Increment() error = %v, want nil", startWPM, err)
		}

		want := startWPM + 1
		got := s.WPM()
		if got != want {
			t.Errorf("after Increment(), WPM() = %d, want %d", got, want)
		}

		if got == state.MaxWPM {
			break
		}
	}

	// Incrementing past max should error and not change speed
	err := s.Increment()
	if err == nil {
		t.Errorf("at %d WPM, Increment() error = nil, want error", state.MaxWPM)
	}

	if got := s.WPM(); got != state.MaxWPM {
		t.Errorf("after Increment(), WPM() = %d, want %d (unchanged value after error)", got, state.MaxWPM)
	}
}

func TestSpeed_Decrement(t *testing.T) {
	s := state.NewSpeed()

	// Decrement from initial to min
	for {
		startWPM := s.WPM()

		err := s.Decrement()
		if err != nil {
			t.Fatalf("at %d WPM, Decrement() error = %v, want nil", startWPM, err)
		}

		want := startWPM - 1
		got := s.WPM()
		if got != want {
			t.Errorf("after Decrement(), WPM() = %d, want %d", got, want)
		}

		if got == state.MinWPM {
			break
		}
	}

	// Decrementing past min should error and not change speed
	err := s.Decrement()
	if err == nil {
		t.Errorf("at %d WPM, Decrement() error = nil, want error", state.MinWPM)
	}

	if got := s.WPM(); got != state.MinWPM {
		t.Errorf("after Decrement(), WPM() = %d, want %d (unchanged value after error)", got, state.MinWPM)
	}
}
