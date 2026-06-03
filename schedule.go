package main

// minuteForHour returns the reminder minute for a given hour.
// Hours before noon trigger at :00, hours from noon onward trigger at :30.
func minuteForHour(hour int) string {
	if hour < 12 {
		return "0"
	}
	return "30"
}
