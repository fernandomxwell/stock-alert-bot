package market

import "math"

// BollingerBands holds upper, middle (SMA), and lower bands.
type BollingerBands struct {
	Upper []float64
	Mid   []float64
	Lower []float64
}

// Stochastic holds %K and %D values.
type Stochastic struct {
	K []float64
	D []float64
}

// calcRSI calculates the Relative Strength Index using Wilder's Smoothing Method.
// Formula: RSI = 100 - (100 / (1 + RS)), RS = avgGain / avgLoss
// Standard industry period = 14 days.
func calcRSI(close []float64, period int) []float64 {
	n := len(close)
	rsi := nanSlice(n)
	if n <= period {
		return rsi
	}

	gains := make([]float64, n)
	losses := make([]float64, n)
	for i := 1; i < n; i++ {
		d := close[i] - close[i-1]
		if d > 0 {
			gains[i] = d
		} else {
			losses[i] = -d
		}
	}

	// Initial average using SMA
	var avgGain, avgLoss float64
	for i := 1; i <= period; i++ {
		avgGain += gains[i]
		avgLoss += losses[i]
	}
	avgGain /= float64(period)
	avgLoss /= float64(period)

	if avgLoss == 0 {
		rsi[period] = 100
	} else {
		rsi[period] = 100 - 100/(1+avgGain/avgLoss)
	}

	// Wilder's smoothing: alpha = 1/period
	alpha := 1.0 / float64(period)
	for i := period + 1; i < n; i++ {
		avgGain = avgGain*(1-alpha) + gains[i]*alpha
		avgLoss = avgLoss*(1-alpha) + losses[i]*alpha
		if avgLoss == 0 {
			rsi[i] = 100
		} else {
			rsi[i] = 100 - 100/(1+avgGain/avgLoss)
		}
	}
	return rsi
}

// calcBollinger calculates Bollinger Bands (default: period=20, multiplier=2.0).
// Upper/Lower = SMA ± (mult × StdDev), covering ~95% of normal movement.
func calcBollinger(close []float64, period int, mult float64) BollingerBands {
	mid := calcSMA(close, period)
	n := len(close)
	upper := nanSlice(n)
	lower := nanSlice(n)

	for i := period - 1; i < n; i++ {
		var variance float64
		for j := i - period + 1; j <= i; j++ {
			d := close[j] - mid[i]
			variance += d * d
		}
		std := math.Sqrt(variance / float64(period))
		upper[i] = mid[i] + mult*std
		lower[i] = mid[i] - mult*std
	}
	return BollingerBands{Upper: upper, Mid: mid, Lower: lower}
}

// calcSMA calculates the Simple Moving Average.
func calcSMA(data []float64, period int) []float64 {
	n := len(data)
	sma := nanSlice(n)
	for i := period - 1; i < n; i++ {
		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += data[j]
		}
		sma[i] = sum / float64(period)
	}
	return sma
}

// calcStochastic calculates the Stochastic Oscillator.
// %K = (Close - LowestLow) / (HighestHigh - LowestLow) × 100
// %D = SMA(3) of %K, used as the signal line.
func calcStochastic(high, low, close []float64, kPeriod, dPeriod int) Stochastic {
	n := len(close)
	k := nanSlice(n)

	for i := kPeriod - 1; i < n; i++ {
		lo, hi := low[i], high[i]
		for j := i - kPeriod + 1; j <= i; j++ {
			if low[j] < lo {
				lo = low[j]
			}
			if high[j] > hi {
				hi = high[j]
			}
		}
		if hi-lo == 0 {
			k[i] = 50 // neutral if no movement
		} else {
			k[i] = (close[i] - lo) / (hi - lo) * 100
		}
	}
	return Stochastic{K: k, D: calcSMA(k, dPeriod)}
}

// calcRollingMax calculates the rolling maximum over a window (used for 52-week high).
func calcRollingMax(data []float64, period int) []float64 {
	n := len(data)
	out := nanSlice(n)
	for i := period - 1; i < n; i++ {
		mx := data[i-period+1]
		for j := i - period + 2; j <= i; j++ {
			if data[j] > mx {
				mx = data[j]
			}
		}
		out[i] = mx
	}
	return out
}

// calcRollingMin calculates the rolling minimum over a window (used for 52-week low).
func calcRollingMin(data []float64, period int) []float64 {
	n := len(data)
	out := nanSlice(n)
	for i := period - 1; i < n; i++ {
		mn := data[i-period+1]
		for j := i - period + 2; j <= i; j++ {
			if data[j] < mn {
				mn = data[j]
			}
		}
		out[i] = mn
	}
	return out
}

// last returns the last non-NaN value from a slice.
func last(data []float64) float64 {
	for i := len(data) - 1; i >= 0; i-- {
		if !math.IsNaN(data[i]) {
			return data[i]
		}
	}
	return math.NaN()
}

func nanSlice(n int) []float64 {
	s := make([]float64, n)
	for i := range s {
		s[i] = math.NaN()
	}
	return s
}
