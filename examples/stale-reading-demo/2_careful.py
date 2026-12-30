# The same script, by someone who remembered that readings go stale.
import sys
import time

MAX_AGE = 5                        # added: the rule

def free_memory_kb():
    with open("/proc/meminfo") as f:
        for line in f:
            if line.startswith("MemAvailable:"):
                return int(line.split()[1])
    raise SystemExit("could not read free memory")

read_at = time.monotonic()         # added: remember when
free = free_memory_kb()
print("free memory (kB):", free, flush=True)

time.sleep(6)                      # getting ready takes a while

if time.monotonic() - read_at > MAX_AGE:       # added: check before acting
    sys.exit("REFUSED: memory reading is too old")

if free > 300000:
    print("STARTING BIG JOB")
else:
    print("NOT ENOUGH MEMORY")
