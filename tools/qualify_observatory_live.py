"""Explicit live-device qualification.

Usage:
    python3 tools/qualify_observatory_live.py \
        /path/to/sic examples/CoreObservatoryLive.sic

Requires an accessible Linux proc/sysfs observation profile.
No device settings are modified.
"""

from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
import http.client
import signal
import socket
import subprocess
import sys
import tempfile
import time


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def verify_report(body):
    entries = [
        item.split("=", 1)
        for item in body.rstrip("\n").split(";")
    ]

    report = dict(entries)

    keys = {
        "provider",
        "provenance",
        "memory_total_KiB",
        "memory_available_KiB",
        "memory_not_available_KiB",
        "memory_reserve_KiB",
        "memory_margin_KiB",
        "cpu_maximum_mdegC",
        "cpu_minimum_mdegC",
        "cpu_spread_mdegC",
        "cpu_threshold_mdegC",
        "cpu_margin_mdegC",
        "cpu_sensor_count",
        "assessment",
    }

    require(len(entries) == len(keys), "duplicate fields")
    require(set(report) == keys, "incorrect report schema")

    require(
        report["provider"] == "linux-proc-sysfs-v1",
        "provider mismatch",
    )

    require(
        report["provenance"] == "MEASURED",
        "provenance mismatch",
    )

    def number(key):
        raw = report[key]
        value = int(raw)
        require(str(value) == raw, "noncanonical integer")
        return value

    total = number("memory_total_KiB")
    available = number("memory_available_KiB")
    occupied = number("memory_not_available_KiB")
    reserve = number("memory_reserve_KiB")
    memory_margin = number("memory_margin_KiB")

    maximum = number("cpu_maximum_mdegC")
    minimum = number("cpu_minimum_mdegC")
    spread = number("cpu_spread_mdegC")
    threshold = number("cpu_threshold_mdegC")
    thermal_margin = number("cpu_margin_mdegC")
    count = number("cpu_sensor_count")

    require(total > 0, "invalid total")
    require(0 <= available <= total, "invalid availability")
    require(occupied == total - available, "memory arithmetic")
    require(reserve == 524288, "reserve policy")
    require(memory_margin == available - reserve, "memory margin")

    require(
        0 <= minimum <= maximum <= 150000,
        "thermal representation",
    )

    require(spread == maximum - minimum, "thermal spread")
    require(threshold == 80000, "thermal policy")
    require(thermal_margin == threshold - maximum, "thermal margin")
    require(count > 0, "missing sensors")

    expected = (
        "WITHIN CONFIGURED POLICY"
        if memory_margin > 0 and thermal_margin > 0
        else "OUTSIDE CONFIGURED POLICY"
    )

    require(report["assessment"] == expected, "assessment mismatch")

    return report


def main():
    binary, application = map(Path, sys.argv[1:])
    binary = binary.resolve()

    source = application.read_text()

    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        port = listener.getsockname()[1]

    old = 'ALTAR AT "127.0.0.1:15081":'
    require(source.count(old) == 1, "unexpected application binding")

    source = source.replace(
        old,
        f'ALTAR AT "127.0.0.1:{port}":',
        1,
    )

    def probe(path):
        connection = http.client.HTTPConnection(
            "127.0.0.1", port, timeout=5
        )

        try:
            connection.request(
                "GET",
                path,
                headers={"Connection": "close"},
            )

            response = connection.getresponse()

            return response.status, response.read().decode()

        finally:
            connection.close()

    def report():
        status, body = probe("/report")
        require(status == 200, (status, body))
        return verify_report(body)

    with tempfile.TemporaryDirectory() as temporary:
        specimen = Path(temporary) / "observatory.sic"
        specimen.write_text(source)

        process = subprocess.Popen(
            [
                str(binary), "run",
                "--observe", str(specimen),
            ],
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )

        try:
            deadline = time.monotonic() + 5

            while True:
                if process.poll() is not None:
                    raise RuntimeError(process.communicate())

                try:
                    require(
                        probe("/health") == (200, "ALIVE\n"),
                        "incorrect readiness response",
                    )
                    break

                except OSError:
                    require(
                        time.monotonic() < deadline,
                        "readiness deadline exceeded",
                    )

                    time.sleep(0.025)

            first = report()

            print("FIRST LIVE REPORT")
            for key, value in first.items():
                print(f"{key}={value}")

            # Subsequent reports must succeed beyond
            # the initial observation freshness interval.
            time.sleep(6)

            def client(_):
                for iteration in range(32):
                    report()
                return 32

            with ThreadPoolExecutor(max_workers=8) as pool:
                count = sum(pool.map(client, range(8)))

            require(count == 256, "incorrect campaign count")

            last = report()

            print("LAST LIVE REPORT")
            for key, value in last.items():
                print(f"{key}={value}")

            process.send_signal(signal.SIGINT)

            stdout, stderr = process.communicate(timeout=20)

            require(process.returncode == 0, "termination failed")
            require(stderr == b"", stderr)
            require(
                b"CORE OBSERVATORY LIVE\n" in stdout,
                "unexpected startup output",
            )

            print(stdout.decode(), end="")

        finally:
            if process.poll() is None:
                process.kill()
                process.communicate()

    with socket.socket() as listener:
        listener.setsockopt(
            socket.SOL_SOCKET, socket.SO_REUSEADDR, 1
        )
        listener.bind(("127.0.0.1", port))
        listener.listen(1)

    print("LIVE COHERENT REPORTS: 258")
    print("LIVE REPORT ARITHMETIC: PASSED")
    print("LIVE REPORT POLICY: PASSED")
    print("GRACEFUL TERMINATION: PASSED")
    print("LISTENER RELEASE: PASSED")


if __name__ == "__main__":
    main()
