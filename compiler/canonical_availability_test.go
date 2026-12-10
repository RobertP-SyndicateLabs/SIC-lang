package compiler

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestCanonicalAvailabilityHTTP(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL AvailabilityQualification.
MODE CHANT.
PROFILE CIVIL.

WORK MAIN:
    ALTAR AT "127.0.0.1:0":
        ROUTE GET "/health" TO ANSWER "ALIVE"
        ROUTE GET "/memory-state" TO ANSWER OBSERVE "memory.availability"
        ROUTE GET "/thermal-state" TO ANSWER OBSERVE "cpu.availability"
        ROUTE GET "/memory" TO ANSWER TEXT(OBSERVE "memory.available")
        ROUTE GET "/thermal" TO ANSWER TEXT(OBSERVE "cpu.temperature.maximum")
        ROUTE GET "/provider" TO ANSWER OBSERVE "source"
        ROUTE GET "/provenance" TO ANSWER OBSERVE "provenance"
    CEASE ALTAR
CEASE WORK.
`

	for _, memory := range []string{
		"AVAILABLE", "UNAVAILABLE", "INVALID",
	} {
		for _, thermal := range []string{
			"AVAILABLE", "UNAVAILABLE", "INVALID",
		} {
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
					testObservationAuthorization(filesystem),
				)

				service, err := ExecuteCanonicalWithAltar(
					ctx, source, "availability.sic", io.Discard,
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

				address := service.BoundAddress()

				observationHTTP(t, address, "/health", 200, "ALIVE\n")

				if filesystem.opens.Load() != 0 {
					t.Fatal("health acquired observations")
				}

				for i := 0; i < 16; i++ {
					observationHTTP(t, address, "/memory-state", 200, memory+"\n")
					observationHTTP(t, address, "/thermal-state", 200, thermal+"\n")
					observationHTTP(t, address, "/provider", 200, "linux-proc-sysfs-v1\n")
					observationHTTP(t, address, "/provenance", 200, "SIMULATED\n")

					if memory == "AVAILABLE" {
						observationHTTP(t, address, "/memory", 200, "2427712\n")
					} else {
						observationHTTP(t, address, "/memory", 500, "internal error\n")
					}

					if thermal == "AVAILABLE" {
						observationHTTP(t, address, "/thermal", 200, "48200\n")
					} else {
						observationHTTP(t, address, "/thermal", 500, "internal error\n")
					}
				}

				if filesystem.memoryReads.Load() != 96 {
					t.Fatal("unexpected acquisition count")
				}
			})
		}
	}
}
