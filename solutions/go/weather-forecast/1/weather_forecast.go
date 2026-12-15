// Package weather provides the weather forecast.
package weather

var (
	// CurrentCondition gives the current condition of the weather.
	CurrentCondition string
	// CurrentLocation provides the current location of the weather forecast.
	CurrentLocation string
)

// Forecast returns the CurrentLocation along with its CurrentCondition.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
