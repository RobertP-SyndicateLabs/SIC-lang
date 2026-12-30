# An ordinary script: check memory, get ready, start the job.
import time

def free_memory_kb():
    with open("/proc/meminfo") as f:
        for line in f:
            if line.startswith("MemAvailable:"):
                return int(line.split()[1])
    raise SystemExit("could not read free memory")

free = free_memory_kb()
print("free memory (kB):", free, flush=True)

time.sleep(6)                      # getting ready takes a while

if free > 300000:
    print("STARTING BIG JOB")
else:
    print("NOT ENOUGH MEMORY")
