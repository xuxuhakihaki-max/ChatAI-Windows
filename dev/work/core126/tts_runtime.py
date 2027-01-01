"""Assemble an isolated CPython embeddable installation from pinned local wheels."""
from pathlib import Path
import hashlib, json, zipfile, sys

root = Path(__file__).resolve().parents[3]
inputs = Path(sys.argv[1])
out = root/'engine/tts'
pins = Path(__file__).with_name('tts_inputs.json')
def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()
for name, digest in json.loads(pins.read_text()).items():
    f = inputs/name
    assert sha(f) == digest, name
    with zipfile.ZipFile(f) as archive:
        assert not archive.testzip()
        archive.extractall(out/'packages' if f.suffix == '.whl' else out)
(out/'python313._pth').write_bytes(b'python313.zip\r\n.\r\npackages\r\n')
manifest = {p.relative_to(out).as_posix():sha(p) for p in sorted(out.rglob('*')) if p.is_file()}
(root/'src/tts.json').write_text(json.dumps(manifest,indent=2)+'\n',encoding='utf-8')
print(len(manifest),'files',sum(p.stat().st_size for p in out.rglob('*') if p.is_file()))
