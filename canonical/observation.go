package canonical

const InvalidObservation DiagnosticCode = "C1-S017"

// ObservationMetricType defines the initial bounded
// observation profile without exposing host paths.
func ObservationMetricType(
	identity string,
) (string, bool) {
	switch identity {
	case "memory.total",
		"memory.available",
		"cpu.temperature.maximum",
		"cpu.temperature.minimum",
		"cpu.sensor.count":
		return "INTEGER", true

	case "source", "provenance", "memory.availability", "cpu.availability":
		return "TEXT", true
	}

	return "", false
}
