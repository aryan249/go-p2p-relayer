package validator

type ThresholdFunc func(total int) int

func DefaultThreshold(numerator, denominator int) ThresholdFunc {
	return func(total int) int {
		required := (total * numerator) / denominator
		if (total*numerator)%denominator != 0 {
			required++
		}
		return required
	}
}
