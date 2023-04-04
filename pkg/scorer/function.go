package scorer

import (
	"math"
	"strconv"
)

// ScoreFunction modifies a base score using a mathematical function.
type ScoreFunction interface {
	Apply(baseScore float64, fieldValue string) float64
	Name() string
}

// FunctionScore combines a base scorer with one or more score functions
// that can boost or modify scores based on document field values.
type FunctionScore struct {
	Functions []FunctionScoreEntry
	ScoreMode FunctionScoreMode
	BoostMode FunctionBoostMode
}

// FunctionScoreEntry pairs a function with a field and optional weight.
type FunctionScoreEntry struct {
	Field    string
	Function ScoreFunction
	Weight   float64
}

// FunctionScoreMode determines how multiple function scores are combined.
type FunctionScoreMode int

const (
	ScoreModeMultiply FunctionScoreMode = iota
	ScoreModeSum
	ScoreModeAvg
	ScoreModeFirst
	ScoreModeMax
	ScoreModeMin
)

// FunctionBoostMode determines how the function score combines with the query score.
type FunctionBoostMode int

const (
	BoostModeMultiply FunctionBoostMode = iota
	BoostModeReplace
	BoostModeSum
	BoostModeAvg
	BoostModeMax
	BoostModeMin
)

// NewFunctionScore creates a new FunctionScore with multiply modes.
func NewFunctionScore() *FunctionScore {
	return &FunctionScore{
		ScoreMode: ScoreModeMultiply,
		BoostMode: BoostModeMultiply,
	}
}

// AddFunction adds a score function for a specific field.
func (fs *FunctionScore) AddFunction(field string, fn ScoreFunction, weight float64) *FunctionScore {
	fs.Functions = append(fs.Functions, FunctionScoreEntry{
		Field:    field,
		Function: fn,
		Weight:   weight,
	})
	return fs
}

// Apply computes the final score by combining the base score with all function scores.
func (fs *FunctionScore) Apply(baseScore float64, fields map[string]string) float64 {
	if len(fs.Functions) == 0 {
		return baseScore
	}

	var functionScores []float64
	for _, entry := range fs.Functions {
		val := fields[entry.Field]
		score := entry.Function.Apply(baseScore, val) * entry.Weight
		functionScores = append(functionScores, score)
	}

	funcScore := fs.combineScores(functionScores)
	return fs.boostScore(baseScore, funcScore)
}

func (fs *FunctionScore) combineScores(scores []float64) float64 {
	if len(scores) == 0 {
		return 1.0
	}

	switch fs.ScoreMode {
	case ScoreModeSum:
		sum := 0.0
		for _, s := range scores {
			sum += s
		}
		return sum
	case ScoreModeAvg:
		sum := 0.0
		for _, s := range scores {
			sum += s
		}
		return sum / float64(len(scores))
	case ScoreModeFirst:
		return scores[0]
	case ScoreModeMax:
		max := scores[0]
		for _, s := range scores[1:] {
			if s > max {
				max = s
			}
		}
		return max
	case ScoreModeMin:
		min := scores[0]
		for _, s := range scores[1:] {
			if s < min {
				min = s
			}
		}
		return min
	default: // ScoreModeMultiply
		product := 1.0
		for _, s := range scores {
			product *= s
		}
		return product
	}
}

func (fs *FunctionScore) boostScore(baseScore, funcScore float64) float64 {
	switch fs.BoostMode {
	case BoostModeReplace:
		return funcScore
	case BoostModeSum:
		return baseScore + funcScore
	case BoostModeAvg:
		return (baseScore + funcScore) / 2
	case BoostModeMax:
		if baseScore > funcScore {
			return baseScore
		}
		return funcScore
	case BoostModeMin:
		if baseScore < funcScore {
			return baseScore
		}
		return funcScore
	default: // BoostModeMultiply
		return baseScore * funcScore
	}
}

// LogFunction applies log1p(factor * value) to boost scores.
type LogFunction struct {
	Factor float64
}

func NewLogFunction(factor float64) *LogFunction {
	return &LogFunction{Factor: factor}
}

func (f *LogFunction) Name() string { return "log" }

func (f *LogFunction) Apply(baseScore float64, fieldValue string) float64 {
	val, err := strconv.ParseFloat(fieldValue, 64)
	if err != nil || val < 0 {
		return 1.0
	}
	return math.Log1p(f.Factor * val)
}

// SqrtFunction applies sqrt(value) to boost scores.
type SqrtFunction struct{}

func NewSqrtFunction() *SqrtFunction {
	return &SqrtFunction{}
}

func (f *SqrtFunction) Name() string { return "sqrt" }

func (f *SqrtFunction) Apply(baseScore float64, fieldValue string) float64 {
	val, err := strconv.ParseFloat(fieldValue, 64)
	if err != nil || val < 0 {
		return 1.0
	}
	return math.Sqrt(val)
}

// LinearDecayFunction applies a linear decay based on distance from
// an origin value. Documents at the origin get full score; documents
// at the scale distance get half the score.
type LinearDecayFunction struct {
	Origin float64
	Scale  float64
	Offset float64
	Decay  float64 // score at scale distance (default 0.5)
}

func NewLinearDecayFunction(origin, scale float64) *LinearDecayFunction {
	return &LinearDecayFunction{
		Origin: origin,
		Scale:  scale,
		Decay:  0.5,
	}
}

func (f *LinearDecayFunction) Name() string { return "linear_decay" }

func (f *LinearDecayFunction) Apply(baseScore float64, fieldValue string) float64 {
	val, err := strconv.ParseFloat(fieldValue, 64)
	if err != nil {
		return 0
	}

	distance := math.Abs(val - f.Origin)
	if distance <= f.Offset {
		return 1.0
	}

	adjustedDist := distance - f.Offset
	if adjustedDist >= f.Scale {
		return f.Decay
	}

	return 1.0 - (1.0-f.Decay)*(adjustedDist/f.Scale)
}

// WeightFunction returns a constant weight regardless of field value.
type WeightFunction struct {
	Weight float64
}

func NewWeightFunction(weight float64) *WeightFunction {
	return &WeightFunction{Weight: weight}
}

func (f *WeightFunction) Name() string { return "weight" }

func (f *WeightFunction) Apply(baseScore float64, fieldValue string) float64 {
	return f.Weight
}
