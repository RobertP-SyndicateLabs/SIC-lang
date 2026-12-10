package compiler

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestObservationAvailabilityGroups(t *testing.T) {
	cases := []struct {
		name    string
		memory  string
		thermal string
	}{
		{"Complete", "AVAILABLE", "AVAILABLE"},
		{"MissingMemory", "UNAVAILABLE", "AVAILABLE"},
		{"MissingThermal", "AVAILABLE", "UNAVAILABLE"},
		{"InvalidMemory", "INVALID", "AVAILABLE"},
		{"InvalidThermal", "AVAILABLE", "INVALID"},
		{"BothMissing", "UNAVAILABLE", "UNAVAILABLE"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := observationFixture()

			switch tc.memory {
			case "UNAVAILABLE":
				delete(fixture, "proc/meminfo")
			case "INVALID":
				fixture["proc/meminfo"].Data =
					[]byte("MemTotal: -1 kB\nMemAvailable: 1 kB\n")
			}

			switch tc.thermal {
			case "UNAVAILABLE", "INVALID":
				for name := range fixture {
					if len(name) >= len("sys/class/thermal/") &&
						name[:len("sys/class/thermal/")] ==
							"sys/class/thermal/" {

						if tc.thermal == "UNAVAILABLE" {
							delete(fixture, name)
						} else if len(name) >= 5 &&
							name[len(name)-5:] == "/temp" {

							fixture[name].Data = []byte("-273000\n")
						}
					}
				}
			}

			provider := observationProvider{
				filesystem: fixture,
			}

			const workers = 8
			const rounds = 16

			var group sync.WaitGroup

			for worker := 0; worker < workers; worker++ {
				group.Add(1)

				go func() {
					defer group.Done()

					for i := 0; i < rounds; i++ {
						observed, err := provider.acquirePartial(
							context.Background())

						if err != nil {
							t.Error(err)
							continue
						}

						if observed.memory.state() != tc.memory ||
							observed.thermal.state() != tc.thermal {

							t.Errorf(
								"states: memory=%s thermal=%s",
								observed.memory.state(),
								observed.thermal.state(),
							)
							continue
						}

						for _, metric := range []struct {
							name  string
							state string
						}{
							{"memory.total", tc.memory},
							{"memory.available", tc.memory},
							{"cpu.temperature.maximum", tc.thermal},
							{"cpu.temperature.minimum", tc.thermal},
							{"cpu.sensor.count", tc.thermal},
						} {
							_, err := observed.value(
								metric.name, "SIMULATED")

							switch metric.state {
							case "AVAILABLE":
								if err != nil {
									t.Error(err)
								}
							case "INVALID":
								if !errors.Is(err, errObservationInvalid) {
									t.Error("invalid metric accepted", metric.name)
								}
							case "UNAVAILABLE":
								if !errors.Is(err, errObservationUnavailable) {
									t.Error("missing metric accepted", metric.name)
								}
							}
						}
					}
				}()
			}

			group.Wait()

			t.Logf("PARTIAL ACQUISITIONS: %d", workers*rounds)
		})
	}
}

func TestObservationAvailabilityCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	filesystem := &observationCountingFS{
		FS: observationFixture(),
	}

	provider := observationProvider{
		filesystem: filesystem,
	}

	_, err := provider.acquirePartial(ctx)

	if !errors.Is(err, context.Canceled) ||
		filesystem.opens.Load() != 0 {

		t.Fatal("cancelled acquisition was not rejected")
	}
}
