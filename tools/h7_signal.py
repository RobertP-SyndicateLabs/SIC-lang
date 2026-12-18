"""Live SIGINT and ALTAR shutdown checks for native Unix CLI builds."""
import pathlib
import select
import signal
import socket
import subprocess
import sys
import tempfile

binary = pathlib.Path(sys.argv[1]).resolve(strict=True)
header = 'LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL InterruptProbe.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n'


def check(path, address=None):
    body = 'SAY: "READY"\nAWAIT 30 SECONDS'
    if address:
        body = (f'ALTAR AT "127.0.0.1:{address[1]}":\n'
                'ROUTE GET "/health" TO ANSWER "ALIVE"\n'
                'CEASE ALTAR\nSAY: "READY"\nSUSTAIN ALTAR')
    path.write_text(header + body + '\nCEASE WORK.\n')
    with subprocess.Popen([str(binary), "run", str(path)], stdin=subprocess.DEVNULL,
                          stdout=subprocess.PIPE, stderr=subprocess.PIPE) as proc:
        try:
            if not select.select([proc.stdout], [], [], 10)[0]:
                raise SystemExit("missing readiness")
            if proc.stdout.readline() != b"READY\n":
                raise SystemExit("unexpected startup: " + repr(proc.communicate(timeout=3)))
            if address:
                with socket.create_connection(address, timeout=4) as client:
                    client.sendall(b"GET /health HTTP/1.0\r\nHost: localhost\r\n\r\n")
                    with client.makefile("rb") as reader:
                        response = reader.read()
                    if b" 200 " not in response.splitlines()[0] or not response.endswith(b"ALIVE\n"):
                        raise SystemExit("unexpected health response")
            proc.send_signal(signal.SIGINT)
            out, err = proc.communicate(timeout=20)
        finally:
            if proc.poll() is None:
                proc.kill()
                proc.wait()
    if out or (address and (proc.returncode or err)) or (
            not address and (proc.returncode != 130 or b"C1-R018" not in err)):
        raise SystemExit(f"interrupt status={proc.returncode} out={out!r} err={err!r}")


with tempfile.TemporaryDirectory() as root:
    path = pathlib.Path(root) / "probe.sic"
    check(path)
    with socket.socket() as reserve:
        reserve.bind(("127.0.0.1", 0))
        address = reserve.getsockname()
    check(path, address)
    with socket.socket() as rebound:
        rebound.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        rebound.bind(address)
        rebound.listen()
    print("H7_SIGINT_AND_REBIND_PASS")
