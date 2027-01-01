"""Static release checks. Use --no-models for the final distribution without weights."""
from pathlib import Path
import argparse,hashlib,struct,zipfile,difflib,json
root=Path(__file__).resolve().parents[3]
def sha(p):
 with p.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
def pe(p):
 with p.open('rb') as f:
  assert f.read(2)==b'MZ',p
  f.seek(60)
  f.seek(struct.unpack('<I',f.read(4))[0])
  assert f.read(4)==b'PE\0\0',p
  fmt,sec,_,_,_,_,flags=struct.unpack('<HHIIIHH',f.read(20))
  assert fmt==0x8664 and sec>=1 and flags&2,p
  hdr=f.read(240)
  assert struct.unpack_from('<H',hdr)[0]==0x20b,p
  return struct.unpack_from('<H',hdr,68)[0],struct.unpack_from('<II',hdr,128)
def verify(no_models=False):
 exe=root/'ChatAI.exe'
 subsystem,resource=pe(exe)
 assert subsystem==2 and min(resource)>0
 assert b'ChatAI-PC-1.3.0' in exe.read_bytes()
 print('Windows x64 GUI PE32+, resource directory present, release ID, EXE SHA-256',sha(exe))
 checks=json.loads((root/'src/engine.json').read_text())
 for name,digest in checks.items():
  p=root/'engine'/name
  assert sha(p)==digest,name
  if p.suffix.lower() in ['.exe','.dll']:pe(p)
 print('Verified engine manifest and Windows x64 binary headers:',len(checks),'files')
 whisper=json.loads((root/'src/whisper.json').read_text())
 assert 'whisper-cli.exe' in whisper and len(whisper)==18
 assert set(whisper)=={p.name for p in (root/'engine/whisper').iterdir()}
 for name,digest in whisper.items():
  p=root/'engine'/'whisper'/name
  assert sha(p)==digest,name
  if p.suffix=='.rsp':
   lines=p.read_text(encoding='utf-8').splitlines()
   assert lines[1]=='../../models/'+p.stem+'.bin' and lines[-2:]==['-f','-']
  else:pe(p)
 print('Whisper x64 CPU verified: 13 binaries and 5 UTF-8 presets.')
 assert 'Windows 1.3.0' in (root/'app/start.html').read_text()
 assert 'voice.css' in (root/'app/chatai.html').read_text()
 assert 'voice-pcm.js' in (root/'app/plus.js').read_text()
 for name in ['README.md','HANDOFF.md','app/voice.css','app/voice-pcm.js','src/voice.go','src/quick_windows.go','src/ui/voice.jsx','src/ui/voice-audio.js','licenses/whisper.cpp-LICENSE.txt']:
  assert (root/name).stat().st_size>0,name
 tts=json.loads((root/'src/tts.json').read_text())
 engine=root/'engine/tts'
 assert set(tts)=={p.relative_to(engine).as_posix() for p in engine.rglob('*') if p.is_file()}
 for path,digest in tts.items():
  f=engine/path
  assert sha(f)==digest,path
  if f.suffix in ('.dll','.pyd','.exe'):pe(f)
 assert 'python.exe' in tts and 'packages/edge_tts/communicate.py' in tts and 'packages/certifi/cacert.pem' in tts
 assert (engine/'python313._pth').read_text().splitlines()==['python313.zip','.','packages']
 with zipfile.ZipFile(engine/'python313.zip') as z:
  assert not z.testzip() and 'asyncio/__init__.pyc' in z.namelist()
 assert b'vi-VN-HoaiMyNeural' in exe.read_bytes()
 assert json.loads((root/'package.json').read_text())['version']=='1.3.0'
 for extra in ('intents.go','navigation.go','foreground_windows.go','shortcut_windows.go','tts.go','tts_reader.py','desktop_commands.go'):
  assert (root/'src'/extra).is_file()
 print('TTS runtime and modules verified, including PE32+ x64 extensions and Python standard library:',len(tts),'files')
 for path in ('src/lan.go','src/ui/phone.js','src/ui/connect.js','app/join.js','app/join.html','app/lan.css','app/connect.js'):
  assert (root/path).stat().st_size>0,path
 assert 'data-lan-open' in (root/'app/start.html').read_text()
 assert 'data-lan-open' in (root/'app/app.js').read_text()
 assert '/api/lan' in (root/'app/connect.js').read_text()
 assert '/api/pair' in (root/'src/lan.go').read_text()
 for name in ['browser_tabs.go','browser_uia_windows.go','web_launch.go','browser_tabs_test.go']:
  assert (root/'src'/name).stat().st_size>0
 assert 'location.replace' in (root/'app/web-launch.js').read_text()
 for symbol in (b'/api/web-launch/',b'SetForegroundWindow',b'SendInput',b'SafeArrayAccessData',b'PostMessageW'):
  assert symbol in exe.read_bytes(),symbol
 print('Checked browser tracking, native UI Automation, window activation and keyboard paths in the Windows build.')
 assert b'__Host-chatai_lan128' in exe.read_bytes()
 assert 'lan-fingerprint' in (root/'app/connect.js').read_text()
 assert 'phonePCM' in (root/'app/plus.js').read_text()
 print('Verified PC controls, phone pairing assets, audio conversion and LAN server files.')
 models=json.loads((root/'src/models.json').read_text())
 mini=next(m for m in models if m['id']=='mini')['files'][0]
 m=root/'models'/mini['name']
 if no_models:
  assert not (root/'models').exists()
  assert not any(p.suffix.lower() in ('.gguf','.bin','.onnx','.wav','.pcm') for p in root.rglob('*'))
  print('Separate weights distribution. No models directory or GGUF. Mini filename',mini['name'])
 else:
  assert m.stat().st_size==mini['size'] and sha(m)==mini['sha']
  assert list((root/'models').glob('*.gguf'))==[m]
  print('Bundled Mini weight verified',m.name)
 assert (root/'app/start.html').read_bytes()==(root/'app/index.html').read_bytes()
 for name in ['app/app.js','app/plus.js','app/start.js','app/check.js','app/documents-worker.js','app/desktop.js','app/code-worker.js','app/quickjs.wasm','ChatAI.png','Them-CUDA.cmd']:
  assert (root/name).stat().st_size>0
 assert (root/'Them-CUDA.cmd').read_bytes().endswith(b'\r\n')
 for rel in ('src/agent.go','src/agent_loop.go','src/agent_ollama.go','src/agent_windows.go','src/agent_screen_windows.go','src/agent_input_windows.go','src/agent_accessibility.ps1','src/ui/agent.jsx','app/agent.css','src/agent_test.go','src/agent_browser_test.go','dev/work/core130/agent_browser.py'):
  assert (root/rel).stat().st_size>0,rel
 assert b'/api/agent/' in exe.read_bytes() and b'minicpm-v:latest' in exe.read_bytes()
 assert 'agent.css' in (root/'app/chatai.html').read_text()
 assert 'Plus.agentRun' in (root/'app/app.js').read_text()
 assert '/api/agent/' in (root/'app/plus.js').read_text()
 assert '1.3.0' in (root/'HANDOFF.md').read_text()
 print('Verified embedded Agent, tool sources, Ollama and UI hooks.')
 print('Verified entry pages, launcher assets, WASM and CUDA script.')
if __name__=='__main__':
 parser=argparse.ArgumentParser(description=__doc__)
 parser.add_argument('--no-models', action='store_true', help='Require all weights to be supplied separately')
 verify(parser.parse_args().no_models)
