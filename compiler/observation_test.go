package compiler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func observationFixture() fstest.MapFS {
	return fstest.MapFS{
		"proc/meminfo": {
			Data: []byte(
				"MemTotal: 11351444 kB\n" +
					"MemAvailable: 2427712 kB\n",
			),
		},

		"sys/class/thermal/thermal_zone0/type": {
			Data: []byte("cpu-0-0-0\n"),
		},

		"sys/class/thermal/thermal_zone0/temp": {
			Data: []byte("42800\n"),
		},

		"sys/class/thermal/thermal_zone1/type": {
			Data: []byte("cpu-0-2-1\n"),
		},

		"sys/class/thermal/thermal_zone1/temp": {
			Data: []byte("48200\n"),
		},

		"sys/class/thermal/thermal_zone2/type": {
			Data: []byte("cpu-hw-trip-0\n"),
		},

		"sys/class/thermal/thermal_zone2/temp": {
			Data: []byte("105000\n"),
		},

		"sys/class/thermal/thermal_zone3/type": {
			Data: []byte("mmw0\n"),
		},

		"sys/class/thermal/thermal_zone3/temp": {
			Data: []byte("-273000\n"),
		},

		"sys/class/thermal/thermal_zone4/type": {
			Data: []byte("battery\n"),
		},

		"sys/class/thermal/thermal_zone4/temp": {
			Data: []byte("31800\n"),
		},
	}
}

func TestObservationFoundationSnapshot(t *testing.T) {
	fixture := observationFixture()

	provider := observationProvider{
		filesystem: fixture,
	}

	first, err := provider.acquire(
		context.Background(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if first.source != "linux-proc-sysfs-v1" ||
		first.started.IsZero() ||
		first.completed.Before(first.started) {
		t.Fatal("invalid acquisition identity")
	}

	if first.memoryTotal.value.String() !=
		"11351444" ||
		first.memoryAvailable.value.String() !=
			"2427712" ||
		first.memoryTotal.unit != "KiB" ||
		first.memoryAvailable.unit != "KiB" {
		t.Fatal("memory representation changed")
	}

	if len(first.cpuTemperatures) != 2 {
		t.Fatal("incorrect CPU sensor selection")
	}

	if first.cpuTemperatures[0].identity !=
		"cpu-0-0-0" ||
		first.cpuTemperatures[1].identity !=
			"cpu-0-2-1" ||
		first.cpuTemperatures[0].value.String() !=
			"42800" ||
		first.cpuTemperatures[1].value.String() !=
			"48200" ||
		first.cpuTemperatures[1].unit != "mdegC" {
		t.Fatal("thermal identity or value changed")
	}

	// Subsequent acquisition must not modify
	// the previously accepted observation.
	fixture["sys/class/thermal/thermal_zone1/temp"].Data = []byte("51000\n")

	second, err := provider.acquire(
		context.Background(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if first.cpuTemperatures[1].value.String() !=
		"48200" ||
		second.cpuTemperatures[1].value.String() !=
			"51000" {
		t.Fatal("observation snapshot isolation failed")
	}
}

func TestObservationFoundationExactIntegers(t *testing.T) {
	total, available, err := observationMemory(
		"MemTotal: 18446744073709551617 kB\n" +
			"MemAvailable: 18446744073709551616 kB\n",
	)

	if err != nil {
		t.Fatal(err)
	}

	difference, err := total.value.sub(
		available.value,
	)

	if err != nil ||
		difference.String() != "1" {
		t.Fatal("expanded integer precision lost")
	}
}

func TestObservationFoundationMemoryRejection(t *testing.T) {
	cases := []struct {
		name     string
		data     string
		expected error
	}{
		{
			"MissingTotal",
			"MemAvailable: 1 kB\n",
			errObservationUnavailable,
		},
		{
			"MissingAvailable",
			"MemTotal: 10 kB\n",
			errObservationUnavailable,
		},
		{
			"DuplicateTotal",
			"MemTotal: 10 kB\n" +
				"MemTotal: 10 kB\n" +
				"MemAvailable: 1 kB\n",
			errObservationInvalid,
		},
		{
			"DuplicateAvailable",
			"MemTotal: 10 kB\n" +
				"MemAvailable: 1 kB\n" +
				"MemAvailable: 1 kB\n",
			errObservationInvalid,
		},
		{
			"WrongUnit",
			"MemTotal: 10 MB\n" +
				"MemAvailable: 1 kB\n",
			errObservationInvalid,
		},
		{
			"Negative",
			"MemTotal: 10 kB\n" +
				"MemAvailable: -1 kB\n",
			errObservationInvalid,
		},
		{
			"ZeroTotal",
			"MemTotal: 0 kB\n" +
				"MemAvailable: 0 kB\n",
			errObservationInvalid,
		},
		{
			"ExcessAvailable",
			"MemTotal: 10 kB\n" +
				"MemAvailable: 11 kB\n",
			errObservationInvalid,
		},
		{
			"Fraction",
			"MemTotal: 10.5 kB\n" +
				"MemAvailable: 1 kB\n",
			errObservationInvalid,
		},
		{
			"Malformed",
			"MemTotal: unknown kB\n" +
				"MemAvailable: 1 kB\n",
			errObservationInvalid,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := observationMemory(
				tc.data,
			)

			if !errors.Is(err, tc.expected) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestObservationFoundationThermalRejection(t *testing.T) {
	for _, raw := range []string{
		"",
		"-273000",
		"-1",
		"150001",
		"42.8",
		"unknown",
		"42000 mdegC",
	} {
		t.Run(raw, func(t *testing.T) {
			_, err := observationTemperature(raw)

			if !errors.Is(
				err, errObservationInvalid,
			) {
				t.Fatal("invalid thermal value accepted")
			}
		})
	}
}

func TestObservationFoundationNoPartialSnapshot(t *testing.T) {
	cases := []struct {
		name     string
		modify   func(fstest.MapFS)
		expected error
	}{
		{
			"MissingTemperature",
			func(f fstest.MapFS) {
				delete(f,
					"sys/class/thermal/thermal_zone1/temp")
			},
			errObservationUnavailable,
		},
		{
			"InvalidTemperature",
			func(f fstest.MapFS) {
				f["sys/class/thermal/thermal_zone1/temp"].
					Data = []byte("-273000\n")
			},
			errObservationInvalid,
		},
		{
			"DuplicateSensor",
			func(f fstest.MapFS) {
				f["sys/class/thermal/thermal_zone1/type"].
					Data = []byte("cpu-0-0-0\n")
			},
			errObservationInvalid,
		},
		{
			"MissingMemory",
			func(f fstest.MapFS) {
				delete(f, "proc/meminfo")
			},
			errObservationUnavailable,
		},
		{
			"OversizedInput",
			func(f fstest.MapFS) {
				f["proc/meminfo"].Data = []byte(
					strings.Repeat(
						"x", observationReadLimit+1,
					),
				)
			},
			errObservationInvalid,
		},
		{
			"ExcessDirectoryEntries",
			func(f fstest.MapFS) {
				for i := 0; i <
					observationZoneLimit+1; i++ {
					f[fmt.Sprintf(
						"sys/class/thermal/extra%d/type",
						i,
					)] = &fstest.MapFile{
						Data: []byte("other\n"),
					}
				}
			},
			errObservationInvalid,
		},
		{
			"NoCPUSensors",
			func(f fstest.MapFS) {
				f["sys/class/thermal/thermal_zone0/type"].
					Data = []byte("gpu\n")
				f["sys/class/thermal/thermal_zone1/type"].
					Data = []byte("gpu\n")
			},
			errObservationUnavailable,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := observationFixture()

			tc.modify(fixture)

			provider := observationProvider{
				filesystem: fixture,
			}

			snapshot, err := provider.acquire(
				context.Background(),
			)

			if !errors.Is(err, tc.expected) {
				t.Fatalf(
					"expected %v got %v",
					tc.expected, err,
				)
			}

			if snapshot.source != "" ||
				!snapshot.started.IsZero() ||
				!snapshot.completed.IsZero() ||
				snapshot.memoryTotal.identity != "" ||
				snapshot.memoryAvailable.identity != "" ||
				len(snapshot.cpuTemperatures) != 0 {
				t.Fatal("partial observation escaped")
			}
		})
	}
}

func TestObservationFoundationCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	provider := observationProvider{
		filesystem: observationFixture(),
	}

	snapshot, err := provider.acquire(ctx)

	if !errors.Is(err, context.Canceled) ||
		snapshot.source != "" {
		t.Fatal("cancelled acquisition published")
	}
}

func TestObservationFoundationLive(t *testing.T) {
	if os.Getenv("SIC_OBSERVATION_LIVE") != "1" {
		t.Skip("explicit live acquisition required")
	}

	provider := observationProvider{
		filesystem: os.DirFS("/"),
	}

	for index := 0; index < 16; index++ {
		snapshot, err := provider.acquire(
			context.Background(),
		)

		if err != nil {
			t.Fatal(err)
		}

		t.Logf(
			"LIVE SNAPSHOT %d source=%s duration=%s",
			index+1,
			snapshot.source,
			snapshot.completed.Sub(snapshot.started),
		)

		t.Logf(
			"MEMORY TOTAL: %s KiB",
			snapshot.memoryTotal.value.String(),
		)

		t.Logf(
			"MEMORY AVAILABLE: %s KiB",
			snapshot.memoryAvailable.value.String(),
		)

		for _, measurement := range snapshot.cpuTemperatures {
			t.Logf(
				"CPU SENSOR %s: %s %s",
				measurement.identity,
				measurement.value.String(),
				measurement.unit,
			)
		}

		t.Logf(
			"CPU SENSOR COUNT: %d",
			len(snapshot.cpuTemperatures),
		)
	}
}
