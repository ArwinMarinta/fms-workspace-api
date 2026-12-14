package helpers

import "math"

func RoundStorage(value float64) float64 {
	return math.Round(value*1000) / 1000
}

func CalculateStorageUsage(totalGB, usedGB float64) float64 {
	if totalGB <= 0 {
		return 0
	}

	return math.Round((usedGB/totalGB)*10000) / 100
}

func CalculateStorageGrowth(previousGB, currentGB float64) float64 {
	return RoundStorage(currentGB - previousGB)
}

func CalculateStorageGrowthPercentage(
	previousGB, currentGB float64,
) *float64 {
	if previousGB <= 0 {
		return nil
	}

	value := math.Round(
		((currentGB-previousGB)/previousGB)*10000,
	) / 100

	return &value
}
