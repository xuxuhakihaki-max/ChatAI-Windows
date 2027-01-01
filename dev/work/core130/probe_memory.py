"""Linux: run the real two-model Go probe and sample only its isolated engine.
Never record command lines, API keys, or the paths of the tester's models.
"""
import os
import subprocess
import time
from pathlib import Path

project = Path(__file__).resolve().parents[3]
root = Path(os.environ['CHATAI_CHECK_ROOT']).resolve(strict=True)
exe = (root / 'engine/llama-server').resolve(strict=True)
logs = project / 'dev/results/core130'
logs.mkdir(parents=True, exist_ok=True)


def sample():
    result = {}
    for proc in Path('/proc').glob('[0-9]*'):
        try:
            if os.readlink(proc / 'exe') != str(exe):
                continue
            # Ignore the lightweight --version preflight. Read only argv[0:2].
            with (proc / 'cmdline').open('rb', buffering=0) as cmd:
                if cmd.read(len(os.fsencode(exe))+4) != os.fsencode(exe)+b'\0-m\0':
                    continue
            status = (proc / 'status').read_text().splitlines()
            result[proc.name] = max(int(x.split()[1]) for x in status
                                    if x.startswith(('VmRSS:', 'VmHWM:')))
        except (OSError, ValueError):
            continue
    return result


if sample():
    raise SystemExit('Use an isolated engine with no other active jobs.')
seen, ended = {}, set()
overlap = False
env = dict(os.environ, LD_LIBRARY_PATH=str(exe.parent), GOMEMLIMIT='256MiB')
with (logs / 'probe-real.log').open('w') as log:
    with subprocess.Popen(['go', 'test', '-buildvcs=false', '-mod=vendor', '-count=1',
                           '-run', '^TestProbeReal$', '-v', '-timeout', '22m', '.'],
                          cwd=project / 'src', env=env, stdout=log, stderr=subprocess.STDOUT) as job:
        while job.poll() is None:
            live = sample()
            overlap |= len(live) > 1
            for pid, kib in live.items():
                if pid not in seen:
                    print('engine', len(seen)+1, 'started', flush=True)
                seen[pid] = max(seen.get(pid, 0), kib)
            for pid in seen.keys() - live.keys() - ended:
                ended.add(pid)
                print('engine', list(seen).index(pid)+1, 'exited', flush=True)
            time.sleep(.05)
remaining = sample()
print('TestProbeReal exit code:', job.returncode)
print('Sampled high water RSS (MiB), in launch order:', [round(n/1024, 1) for n in seen.values()])
print('Overlapping engine processes observed (50 ms sampling):', overlap)
print('Remaining engine processes:', len(remaining))
if job.returncode or len(seen) != 2 or not all(seen.values()) or overlap or remaining:
    raise SystemExit('Probe failed. Check probe-real.log.')
print('PASS Mini -> Vision, both processes exited. RSS is not GPU VRAM.')
