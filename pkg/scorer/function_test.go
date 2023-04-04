package scorer

import (
	"math"
	"testing"
)

func TestLogFunction(t *testing.T) {
	f := NewLogFunction(1.0)
	if f.Name() != "log" {
		t.Errorf("expected 'log', got %q", f.Name())
	}

	score := f.Apply(1.0, "100")
	expected := math.Log1p(100)
	if math.Abs(score-expected) > 0.001 {
		t.Errorf("expected %.4f, got %.4f", expected, score)
	}

	// Invalid value
	score = f.Apply(1.0, "invalid")
	if score != 1.0 {
		t.Errorf("expected 1.0 for invalid, got %f", score)
	}
}

func TestSqrtFunction(t *testing.T) {
	f := NewSqrtFunction()
	if f.Name() != "sqrt" {
		t.Errorf("expected 'sqrt', got %q", f.Name())
	}

	score := f.Apply(1.0, "16")
	if math.Abs(score-4.0) > 0.001 {
		t.Errorf("expected 4.0, got %f", score)
	}

	score = f.Apply(1.0, "invalid")
	if score != 1.0 {
		t.Errorf("expected 1.0 for invalid, got %f", score)
	}
}

func TestLinearDecayFunction(t *testing.T) {
	f := NewLinearDecayFunction(0, 10)
	if f.Name() != "linear_decay" {
		t.Errorf("expected 'linear_decay', got %q", f.Name())
	}

	// At origin
	score := f.Apply(1.0, "0")
	if math.Abs(score-1.0) > 0.001 {
		t.Errorf("expected 1.0 at origin, got %f", score)
	}

	// At scale distance
	score = f.Apply(1.0, "10")
	if math.Abs(score-0.5) > 0.001 {
		t.Errorf("expected 0.5 at scale, got %f", score)
	}

	// Halfway
	score = f.Apply(1.0, "5")
	if score < 0.5 || score > 1.0 {
		t.Errorf("expected score between 0.5 and 1.0, got %f", score)
	}
}

func TestWeightFunction(t *testing.T) {
	f := NewWeightFunction(2.5)
	score := f.Apply(1.0, "anything")
	if score != 2.5 {
		t.Errorf("expected 2.5, got %f", score)
	}
}

func TestFunctionScore_Multiply(t *testing.T) {
	fs := NewFunctionScore()
	fs.AddFunction("popularity", NewLogFunction(1.0), 1.0)

	fields := map[string]string{"popularity": "100"}
	score := fs.Apply(2.0, fields)

	expected := 2.0 * math.Log1p(100)
	if math.Abs(score-expected) > 0.001 {
		t.Errorf("expected %.4f, got %.4f", expected, score)
	}
}

func TestFunctionScore_SumMode(t *testing.T) {
	fs := NewFunctionScore()
	fs.ScoreMode = ScoreModeSum
	fs.BoostMode = BoostModeSum
	fs.AddFunction("views", NewWeightFunction(10.0), 1.0)
	fs.AddFunction("likes", NewWeightFunction(5.0), 1.0)

	fields := map[string]string{"views": "100", "likes": "50"}
	score := fs.Apply(1.0, fields)

	// Sum of functions = 10 + 5 = 15, boost sum = 1 + 15 = 16
	if math.Abs(score-16.0) > 0.001 {
		t.Errorf("expected 16.0, got %f", score)
	}
}

func TestFunctionScore_NoFunctions(t *testing.T) {
	fs := NewFunctionScore()
	score := fs.Apply(5.0, map[string]string{})
	if score != 5.0 {
		t.Errorf("expected base score 5.0, got %f", score)
	}
}

func TestFunctionScore_Replace(t *testing.T) {
	fs := NewFunctionScore()
	fs.BoostMode = BoostModeReplace
	fs.AddFunction("rank", NewWeightFunction(42.0), 1.0)

	score := fs.Apply(1.0, map[string]string{"rank": "1"})
	if math.Abs(score-42.0) > 0.001 {
		t.Errorf("expected 42.0 (replace mode), got %f", score)
	}
}

func TestFunctionScore_MaxMode(t *testing.T) {
	fs := NewFunctionScore()
	fs.ScoreMode = ScoreModeMax
	fs.BoostMode = BoostModeMultiply
	fs.AddFunction("a", NewWeightFunction(3.0), 1.0)
	fs.AddFunction("b", NewWeightFunction(7.0), 1.0)

	score := fs.Apply(2.0, map[string]string{})
	// max(3, 7) = 7, multiply with base 2 = 14
	if math.Abs(score-14.0) > 0.001 {
		t.Errorf("expected 14.0, got %f", score)
	}
}

func TestFunctionScore_MinMode(t *testing.T) {
	fs := NewFunctionScore()
	fs.ScoreMode = ScoreModeMin
	fs.BoostMode = BoostModeMultiply
	fs.AddFunction("a", NewWeightFunction(3.0), 1.0)
	fs.AddFunction("b", NewWeightFunction(7.0), 1.0)

	score := fs.Apply(2.0, map[string]string{})
	// min(3, 7) = 3, multiply with base 2 = 6
	if math.Abs(score-6.0) > 0.001 {
		t.Errorf("expected 6.0, got %f", score)
	}
}

func TestFunctionScore_AvgMode(t *testing.T) {
	fs := NewFunctionScore()
	fs.ScoreMode = ScoreModeAvg
	fs.BoostMode = BoostModeMultiply
	fs.AddFunction("a", NewWeightFunction(4.0), 1.0)
	fs.AddFunction("b", NewWeightFunction(6.0), 1.0)

	score := fs.Apply(1.0, map[string]string{})
	// avg(4, 6) = 5, multiply = 5
	if math.Abs(score-5.0) > 0.001 {
		t.Errorf("expected 5.0, got %f", score)
	}
}
