package compiler

import (
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestObservatoryPartialReporting(t *testing.T) {
	data, err := os.ReadFile("../examples/CoreObservatoryLive.sic")
	if err != nil {
		t.Fatal(err)
	}

	source := strings.Replace(string(data),
		`ALTAR AT "127.0.0.1:15081":`,
		`ALTAR AT "127.0.0.1:0":`, 1)

	source = strings.Replace(source,
		"    SUSTAIN ALTAR\n", "", 1)

	states := []string{"AVAILABLE", "UNAVAILABLE", "INVALID"}

	for _, memory := range states {
		for _, thermal := range states {
			if memory == "AVAILABLE" && thermal == "AVAILABLE" {
				continue
			}

			t.Run(memory+"-"+thermal, func(t *testing.T) {
				fixture := observationFixture()

				switch memory {
				case "UNAVAILABLE":
					delete(fixture, "proc/meminfo")
				case "INVALID":
					fixture["proc/meminfo"].Data =
						[]byte("MemTotal: -1 kB\nMemAvailable: 1 kB\n")
				}

				for name := range fixture {
					if strings.HasPrefix(name, "sys/class/thermal/") {
						if thermal == "UNAVAILABLE" {
							delete(fixture, name)
						} else if thermal == "INVALID" &&
							strings.HasSuffix(name, "/temp") {
							fixture[name].Data = []byte("-273000\n")
						}
					}
				}

				filesystem := &observationCountingFS{FS: fixture}

				ctx := withObservationScope(
					context.Background(),
					testObservationAuthorization(filesystem))

				service, err := ExecuteCanonicalWithAltar(
					ctx, source, "partial.sic", io.Discard)

				if service != nil {
					defer func() {
						shutdown, cancel := context.WithTimeout(
							context.Background(), 5*time.Second)
						defer cancel()
						if err := service.Shutdown(shutdown); err != nil {
							t.Error(err)
						}
					}()
				}

				if err != nil || service == nil {
					t.Fatal(err)
				}

				address := service.BoundAddress()

				expected := "provider=linux-proc-sysfs-v1" +
					";provenance=SIMULATED;completeness=PARTIAL" +
					";memory_state=" + memory

				memoryAnswer := memory
				thermalAnswer := thermal

				if memory == "AVAILABLE" {
					expected += ";memory_total_KiB=11351444" +
						";memory_available_KiB=2427712" +
						";memory_not_available_KiB=8923732" +
						";memory_reserve_KiB=524288" +
						";memory_margin_KiB=1903424"

					memoryAnswer = "ABOVE CONFIGURED RESERVE"
				}

				expected += ";cpu_state=" + thermal

				if thermal == "AVAILABLE" {
					expected += ";cpu_maximum_mdegC=48200" +
						";cpu_minimum_mdegC=42800" +
						";cpu_spread_mdegC=5400" +
						";cpu_threshold_mdegC=80000" +
						";cpu_margin_mdegC=31800" +
						";cpu_sensor_count=2"

					thermalAnswer = "BELOW CONFIGURED THRESHOLD"
				}

				expected += ";assessment=INDETERMINATE\n"

				var group sync.WaitGroup

				for worker := 0; worker < 8; worker++ {
					group.Add(1)
					go func() {
						defer group.Done()

						for i := 0; i < 16; i++ {
							observationHTTP(t, address,
								"/report", 200, expected)
						}
					}()
				}

				group.Wait()

				if filesystem.memoryReads.Load() != 128 {
					t.Fatal("report acquisition mismatch")
				}

				observationHTTP(t, address,
					"/memory", 200, memoryAnswer+"\n")
				observationHTTP(t, address,
					"/thermal", 200, thermalAnswer+"\n")
				observationHTTP(t, address,
					"/integrity", 200, "INDETERMINATE\n")
				observationHTTP(t, address,
					"/memory/state", 200, memory+"\n")
				observationHTTP(t, address,
					"/thermal/state", 200, thermal+"\n")

				if filesystem.memoryReads.Load() != 133 {
					t.Fatal("endpoint acquisition mismatch")
				}

				t.Log("PARTIAL REPORTS: 128")
			})
		}
	}
}
