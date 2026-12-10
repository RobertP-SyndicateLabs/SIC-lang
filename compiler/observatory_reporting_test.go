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

func TestObservatoryCoherentReporting(t *testing.T) {
	data, err := os.ReadFile("../examples/CoreObservatoryLive.sic")
	if err != nil {
		t.Fatal(err)
	}

	source := string(data)

	if strings.Count(source, `ALTAR AT "127.0.0.1:15081":`) != 1 ||
		strings.Count(source, "    SUSTAIN ALTAR\n") != 1 {
		t.Fatal("application lifecycle changed")
	}

	source = strings.Replace(source,
		`ALTAR AT "127.0.0.1:15081":`,
		`ALTAR AT "127.0.0.1:0":`, 1)

	source = strings.Replace(source,
		"    SUSTAIN ALTAR\n", "", 1)

	cases := []struct {
		name, total, available, maximum               string
		occupied, memoryMargin, thermalMargin, spread string
		within                                        bool
	}{
		{"Nominal", "11351444", "2427712", "48200",
			"8923732", "1903424", "31800", "5400", true},
		{"MemoryEqual", "11351444", "524288", "48200",
			"10827156", "0", "31800", "5400", false},
		{"MemoryDeficit", "11351444", "524287", "48200",
			"10827157", "-1", "31800", "5400", false},
		{"ThermalEqual", "11351444", "2427712", "80000",
			"8923732", "1903424", "0", "37200", false},
		{"ThermalExceeded", "11351444", "2427712", "80001",
			"8923732", "1903424", "-1", "37201", false},
		{"BothExceeded", "11351444", "524287", "80001",
			"10827157", "-1", "-1", "37201", false},
		{"Expanded", "18446744073709551617",
			"18446744073709551616", "48200",
			"1", "18446744073709027328", "31800", "5400", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := observationFixture()

			fixture["proc/meminfo"].Data = []byte(
				"MemTotal: " + tc.total + " kB\n" +
					"MemAvailable: " + tc.available + " kB\n")

			fixture["sys/class/thermal/thermal_zone1/temp"].Data =
				[]byte(tc.maximum + "\n")

			filesystem := &observationCountingFS{FS: fixture}

			ctx := withObservationScope(
				context.Background(),
				testObservationAuthorization(filesystem))

			service, err := ExecuteCanonicalWithAltar(
				ctx, source, "reporting.sic", io.Discard)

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

			if filesystem.opens.Load() != 0 {
				t.Fatal("startup acquired observations")
			}

			assessment := "OUTSIDE CONFIGURED POLICY"
			if tc.within {
				assessment = "WITHIN CONFIGURED POLICY"
			}

			expected := strings.Join([]string{
				"provider=linux-proc-sysfs-v1",
				"provenance=SIMULATED",
				"memory_total_KiB=" + tc.total,
				"memory_available_KiB=" + tc.available,
				"memory_not_available_KiB=" + tc.occupied,
				"memory_reserve_KiB=524288",
				"memory_margin_KiB=" + tc.memoryMargin,
				"cpu_maximum_mdegC=" + tc.maximum,
				"cpu_minimum_mdegC=42800",
				"cpu_spread_mdegC=" + tc.spread,
				"cpu_threshold_mdegC=80000",
				"cpu_margin_mdegC=" + tc.thermalMargin,
				"cpu_sensor_count=2",
				"assessment=" + assessment,
			}, ";") + "\n"

			address := service.BoundAddress()

			var group sync.WaitGroup

			for worker := 0; worker < 8; worker++ {
				group.Add(1)
				go func() {
					defer group.Done()
					for round := 0; round < 16; round++ {
						observationHTTP(
							t, address, "/report", 200, expected)
					}
				}()
			}

			group.Wait()

			if filesystem.memoryReads.Load() != 128 ||
				filesystem.opens.Load() != 128*9 {
				t.Fatal("report acquisition count mismatch")
			}

			observationHTTP(
				t, address, "/integrity", 200, assessment+"\n")

			if filesystem.memoryReads.Load() != 129 {
				t.Fatal("independent integrity acquisition mismatch")
			}

			t.Log("COHERENT REPORTS: 128")
		})
	}
}
