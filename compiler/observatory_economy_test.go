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

func TestObservatoryEndpointEconomy(t *testing.T) {
	data, err := os.ReadFile("../examples/CoreObservatoryLive.sic")
	if err != nil {
		t.Fatal(err)
	}

	source := string(data)

	if strings.Count(source, `ALTAR AT "127.0.0.1:15081":`) != 1 ||
		strings.Count(source, "    SUSTAIN ALTAR\n") != 1 {
		t.Fatal("unexpected application lifecycle")
	}

	source = strings.Replace(source,
		`ALTAR AT "127.0.0.1:15081":`,
		`ALTAR AT "127.0.0.1:0":`, 1)

	source = strings.Replace(source,
		"    SUSTAIN ALTAR\n", "", 1)

	report := strings.Join([]string{
		"provider=linux-proc-sysfs-v1",
		"provenance=SIMULATED",
		"memory_total_KiB=11351444",
		"memory_available_KiB=2427712",
		"memory_not_available_KiB=8923732",
		"memory_reserve_KiB=524288",
		"memory_margin_KiB=1903424",
		"cpu_maximum_mdegC=48200",
		"cpu_minimum_mdegC=42800",
		"cpu_spread_mdegC=5400",
		"cpu_threshold_mdegC=80000",
		"cpu_margin_mdegC=31800",
		"cpu_sensor_count=2",
		"assessment=WITHIN CONFIGURED POLICY",
	}, ";")

	cases := []struct {
		endpoint, expected string
		opens, memoryReads int64
	}{
		{"health", "ALIVE", 0, 0},
		{"source", "SIMULATED", 0, 0},
		{"provider", "linux-proc-sysfs-v1", 0, 0},
		{"memory/state", "AVAILABLE", 1, 1},
		{"memory", "ABOVE CONFIGURED RESERVE", 1, 1},
		{"thermal/state", "AVAILABLE", 8, 0},
		{"thermal", "BELOW CONFIGURED THRESHOLD", 8, 0},
		{"integrity", "WITHIN CONFIGURED POLICY", 9, 1},
		{"report", report, 9, 1},
	}

	for _, tc := range cases {
		t.Run(tc.endpoint, func(t *testing.T) {
			filesystem := &observationCountingFS{
				FS: observationFixture(),
			}

			ctx := withObservationScope(
				context.Background(),
				testObservationAuthorization(filesystem),
			)

			service, err := ExecuteCanonicalWithAltar(
				ctx, source, "economy.sic", io.Discard,
			)

			if service != nil {
				defer func() {
					shutdown, cancel := context.WithTimeout(
						context.Background(), 5*time.Second,
					)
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
				t.Fatal("startup acquired hardware information")
			}

			const workers = 8
			const rounds = 16

			var group sync.WaitGroup

			address := service.BoundAddress()

			for i := 0; i < workers; i++ {
				group.Add(1)
				go func() {
					defer group.Done()

					for j := 0; j < rounds; j++ {
						observationHTTP(
							t, address,
							"/"+tc.endpoint,
							200, tc.expected+"\n",
						)
					}
				}()
			}

			group.Wait()

			if filesystem.opens.Load() != workers*rounds*tc.opens {
				t.Fatalf("opens=%d expected=%d",
					filesystem.opens.Load(),
					workers*rounds*tc.opens)
			}

			if filesystem.memoryReads.Load() != workers*rounds*tc.memoryReads {
				t.Fatal("memory dependency mismatch")
			}

			t.Logf(
				"REQUESTS=%d OPENS_PER_REQUEST=%d MEMORY_READS=%d",
				workers*rounds, tc.opens,
				filesystem.memoryReads.Load(),
			)
		})
	}
}
