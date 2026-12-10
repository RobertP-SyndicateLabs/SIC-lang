package compiler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"time"
)

const observationReadLimit = 64 * 1024
const observationZoneLimit = 256

var errObservationUnavailable = errors.New(
	"observation unavailable",
)

var errObservationInvalid = errors.New(
	"invalid observation",
)

// Measurements retain exact numerical values.
// Units and identity remain separate from magnitude.
type observationMeasurement struct {
	identity string
	unit     string
	value    sicInteger
}

// A completed observation is independent of the
// provider's subsequent acquisition activity.
//
// The interval describes sequential acquisition,
// not simultaneous physical sensor sampling.
type observationSnapshot struct {
	source    string
	started   time.Time
	completed time.Time

	memoryTotal     observationMeasurement
	memoryAvailable observationMeasurement

	cpuTemperatures []observationMeasurement
}

// The provider receives an explicit filesystem.
// Manuscripts do not select arbitrary host paths.
type observationProvider struct {
	filesystem fs.FS
}

func observationRead(
	ctx context.Context,
	filesystem fs.FS,
	path string,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	file, err := filesystem.Open(path)

	if err != nil {
		return "", fmt.Errorf(
			"%w: %s",
			errObservationUnavailable, path,
		)
	}

	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(
			file,
			observationReadLimit+1,
		),
	)

	if err := ctx.Err(); err != nil {
		return "", err
	}

	if err != nil {
		return "", fmt.Errorf(
			"%w: %s",
			errObservationUnavailable, path,
		)
	}

	if len(data) > observationReadLimit {
		return "", fmt.Errorf(
			"%w: read limit",
			errObservationInvalid,
		)
	}

	return string(data), nil
}

func observationInteger(
	raw string,
) (sicInteger, error) {
	raw = strings.TrimSpace(raw)

	if raw == "" {
		return sicInteger{},
			errObservationInvalid
	}

	digits := raw

	if strings.HasPrefix(digits, "-") {
		digits = digits[1:]
	}

	if digits == "" {
		return sicInteger{},
			errObservationInvalid
	}

	for _, character := range digits {
		if character < '0' ||
			character > '9' {
			return sicInteger{},
				errObservationInvalid
		}
	}

	value, err := parseInteger(raw)

	if err != nil {
		return sicInteger{}, fmt.Errorf(
			"%w: integer representation",
			errObservationInvalid,
		)
	}

	return value, nil
}

func observationMemory(
	raw string,
) (
	observationMeasurement,
	observationMeasurement,
	error,
) {
	values := make(map[string]sicInteger)

	for _, line := range strings.Split(
		raw, "\n",
	) {
		fields := strings.Fields(line)

		if len(fields) == 0 {
			continue
		}

		key := fields[0]

		if key != "MemTotal:" &&
			key != "MemAvailable:" {
			continue
		}

		if len(fields) != 3 ||
			fields[2] != "kB" {
			return observationMeasurement{},
				observationMeasurement{},
				errObservationInvalid
		}

		if _, exists := values[key]; exists {
			return observationMeasurement{},
				observationMeasurement{},
				errObservationInvalid
		}

		value, err := observationInteger(
			fields[1],
		)

		if err != nil || value.sign() < 0 {
			return observationMeasurement{},
				observationMeasurement{},
				errObservationInvalid
		}

		values[key] = value
	}

	total, totalExists := values["MemTotal:"]
	available, availableExists :=
		values["MemAvailable:"]

	if !totalExists || !availableExists {
		return observationMeasurement{},
			observationMeasurement{},
			errObservationUnavailable
	}

	if total.sign() <= 0 ||
		available.cmp(total) > 0 {
		return observationMeasurement{},
			observationMeasurement{},
			errObservationInvalid
	}

	return observationMeasurement{
			identity: "memory.total",
			unit:     "KiB",
			value:    total,
		}, observationMeasurement{
			identity: "memory.available",
			unit:     "KiB",
			value:    available,
		}, nil
}

var observationCPUIdentity = regexp.MustCompile(
	`^cpu-[0-9]+-[0-9]+-[0-9]+$`,
)

var observationZoneIdentity = regexp.MustCompile(
	`^thermal_zone[0-9]+$`,
)

// Initial platform-specific profile.
//
// Only the observed CPU sensor naming family
// participates. Trip entries, GPU, battery,
// modem and other sensor classes are excluded.
//
// The provisional acceptance range is a data
// validation policy, not an operating safety limit.
func observationTemperature(
	raw string,
) (sicInteger, error) {
	value, err := observationInteger(raw)

	if err != nil {
		return sicInteger{}, err
	}

	minimum := integerFromInt64(0)
	maximum := integerFromInt64(150000)

	if value.cmp(minimum) < 0 ||
		value.cmp(maximum) > 0 {
		return sicInteger{},
			errObservationInvalid
	}

	return value, nil
}

func (p observationProvider) acquire(
	ctx context.Context,
) (observationSnapshot, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if err := ctx.Err(); err != nil {
		return observationSnapshot{}, err
	}

	if p.filesystem == nil {
		return observationSnapshot{},
			errObservationUnavailable
	}

	candidate := observationSnapshot{
		source:  "linux-proc-sysfs-v1",
		started: time.Now(),
	}

	if err := p.acquireMemory(ctx, &candidate); err != nil {
		return observationSnapshot{}, err
	}

	if err := p.acquireThermal(ctx, &candidate); err != nil {
		return observationSnapshot{}, err
	}

	if err := ctx.Err(); err != nil {
		return observationSnapshot{}, err
	}

	candidate.completed = time.Now()

	return candidate, nil
}

func (p observationProvider) acquireMemory(
	ctx context.Context,
	candidate *observationSnapshot,
) error {
	rawMemory, err := observationRead(
		ctx, p.filesystem, "proc/meminfo",
	)

	if err != nil {
		return err
	}

	candidate.memoryTotal,
		candidate.memoryAvailable,
		err = observationMemory(rawMemory)

	if err != nil {
		return err
	}

	return nil
}

func (p observationProvider) acquireThermal(
	ctx context.Context,
	candidate *observationSnapshot,
) error {
	directory := "sys/class/thermal"

	thermalDirectory, err :=
		p.filesystem.Open(directory)

	if err != nil {
		return errObservationUnavailable
	}

	reader, ok :=
		thermalDirectory.(fs.ReadDirFile)

	if !ok {
		thermalDirectory.Close()

		return errObservationUnavailable
	}

	// Bound directory enumeration rather than
	// first loading an unlimited directory.
	zones, err := reader.ReadDir(
		observationZoneLimit + 1,
	)

	thermalDirectory.Close()

	if err != nil && err != io.EOF {
		return errObservationUnavailable
	}

	if len(zones) > observationZoneLimit {
		return errObservationInvalid
	}

	// Directory order must not determine
	// the published measurement ordering.
	names := make([]string, 0, len(zones))

	for _, zone := range zones {
		name := zone.Name()

		if observationZoneIdentity.MatchString(
			name,
		) {
			names = append(names, name)
		}
	}

	sort.Strings(names)

	seen := make(map[string]bool)

	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}

		base := directory + "/" + name

		rawType, err := observationRead(
			ctx, p.filesystem, base+"/type",
		)

		if err != nil {
			return err
		}

		identity := strings.TrimSpace(rawType)

		if !observationCPUIdentity.MatchString(
			identity,
		) {
			continue
		}

		if seen[identity] {
			return errObservationInvalid
		}

		rawTemperature, err := observationRead(
			ctx, p.filesystem, base+"/temp",
		)

		if err != nil {
			return err
		}

		temperature, err :=
			observationTemperature(
				rawTemperature,
			)

		if err != nil {
			return err
		}

		seen[identity] = true

		candidate.cpuTemperatures = append(
			candidate.cpuTemperatures,
			observationMeasurement{
				identity: identity,
				unit:     "mdegC",
				value:    temperature,
			},
		)
	}

	if len(candidate.cpuTemperatures) == 0 {
		return errObservationUnavailable
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return nil
}
