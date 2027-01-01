package scene

import "testing"

func TestValidateInputBounds(t *testing.T) {
	ok := FieldInput{Resolution: 8, Frequency: 1.2, Phase: 0}
	if err := ValidateInput(ok); err != nil {
		t.Fatal(err)
	}
	if err := ValidateInput(FieldInput{Resolution: 3, Frequency: 1.2, Phase: 0}); err == nil {
		t.Fatal("resolution 3 must fail")
	}
	if err := ValidateInput(FieldInput{Resolution: 25, Frequency: 1.2, Phase: 0}); err == nil {
		t.Fatal("resolution 25 must fail")
	}
	if err := ValidateInput(FieldInput{Resolution: 8, Frequency: 0.01, Phase: 0}); err == nil {
		t.Fatal("low frequency must fail")
	}
}

func TestStoreGetCopiesPoints(t *testing.T) {
	store := NewStore(t.TempDir())
	points := make([]Point, 64)
	scene := Scene{Resolution: 4, Frequency: 1, Phase: 0, PointCount: 64, ValueMin: 0, ValueMax: 1, Points: points}
	if err := store.Put(scene); err != nil {
		t.Fatal(err)
	}
	got, ok := store.Get()
	if !ok {
		t.Fatal("expected scene")
	}
	got.Points[0].X = 99
	again, _ := store.Get()
	if again.Points[0].X == 99 {
		t.Fatal("Get must return a copy of points")
	}
}
