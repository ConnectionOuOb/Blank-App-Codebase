package scene

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
)

const (
	MinResolution = 4
	MaxResolution = 24
	MinFrequency  = 0.1
	MaxFrequency  = 8.0
)

type Point struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Z     float64 `json:"z"`
	Value float64 `json:"value"`
}

type Scene struct {
	Resolution uint32  `json:"resolution"`
	Frequency  float64 `json:"frequency"`
	Phase      float64 `json:"phase"`
	PointCount int     `json:"point_count"`
	ValueMin   float64 `json:"value_min"`
	ValueMax   float64 `json:"value_max"`
	Points     []Point `json:"points"`
}

type FieldInput struct {
	Resolution uint32  `json:"resolution"`
	Frequency  float64 `json:"frequency"`
	Phase      float64 `json:"phase"`
}

func ValidateInput(in FieldInput) error {
	if in.Resolution < MinResolution || in.Resolution > MaxResolution {
		return fmt.Errorf("RESOLUTION_OUT_OF_RANGE")
	}
	if !finite(in.Frequency) || in.Frequency < MinFrequency || in.Frequency > MaxFrequency {
		return fmt.Errorf("FREQUENCY_OUT_OF_RANGE")
	}
	if !finite(in.Phase) {
		return fmt.Errorf("PHASE_NOT_FINITE")
	}
	return nil
}

func (s Scene) Validate() error {
	if s.Resolution < MinResolution || s.Resolution > MaxResolution {
		return fmt.Errorf("invalid resolution")
	}
	want := int(s.Resolution) * int(s.Resolution) * int(s.Resolution)
	if s.PointCount != want || len(s.Points) != want {
		return fmt.Errorf("point count mismatch")
	}
	if !finite(s.Frequency) || !finite(s.Phase) || !finite(s.ValueMin) || !finite(s.ValueMax) {
		return fmt.Errorf("non-finite scene stats")
	}
	for _, p := range s.Points {
		if !finite(p.X) || !finite(p.Y) || !finite(p.Z) || !finite(p.Value) {
			return fmt.Errorf("non-finite point")
		}
	}
	return nil
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func cloneScene(src Scene) Scene {
	out := src
	if src.Points != nil {
		out.Points = append([]Point(nil), src.Points...)
	}
	return out
}

type Store struct {
	mu      sync.RWMutex
	current *Scene
	path    string
}

func NewStore(dataDir string) *Store {
	return &Store{path: filepath.Join(dataDir, "scene.json")}
}

func (s *Store) Get() (Scene, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.current == nil {
		return Scene{}, false
	}
	return cloneScene(*s.current), true
}

func (s *Store) Put(next Scene) error {
	if err := next.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o750); err != nil {
		return err
	}
	payload, err := json.Marshal(next)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, payload, 0o640); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	copied := cloneScene(next)
	s.mu.Lock()
	s.current = &copied
	s.mu.Unlock()
	return nil
}

func (s *Store) Load() error {
	payload, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var next Scene
	if err := json.Unmarshal(payload, &next); err != nil {
		return err
	}
	if err := next.Validate(); err != nil {
		return err
	}
	copied := cloneScene(next)
	s.mu.Lock()
	s.current = &copied
	s.mu.Unlock()
	return nil
}
