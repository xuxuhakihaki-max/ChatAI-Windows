"""Serve the real built UI with a small SSE fixture. Synthetic inputs only."""
from browser_ui import *
from http.server import ThreadingHTTPServer,SimpleHTTPRequestHandler
import threading,os
app=APP
class Fixture(SimpleHTTPRequestHandler):
 def __init__(self,*args):super().__init__(*args,directory=str(app))
 def log_message(self,*args):pass
 def send(self,s,mime):
  data=s.encode()
  self.send_response(200);self.send_header('Content-Type',mime);self.send_header('Content-Length',str(len(data)));self.end_headers();self.wfile.write(data)
 def do_GET(self):
  state={"ID":"vision","Phase":"ready","Device":"CPU"}
  if self.path=='/local.js':return self.send('window.ChatAIState='+json.dumps(state)+';window.ChatAILocal="Fixture";window.ChatAIVision=true;','text/javascript')
  if self.path=='/api/status':return self.send(json.dumps(dict(state=state)),'application/json')
  super().do_GET()
 def do_POST(self):
  if self.path!='/v1/chat/completions':return self.send('','text/plain')
  obj=json.loads(self.rfile.read(int(self.headers['Content-Length'])))
  self.server.posts.append(obj)
  self.send_response(200);self.send_header('Content-Type','text/event-stream; charset=utf-8');self.end_headers()
  def write(data):
   self.wfile.write(('data: '+(json.dumps(data,ensure_ascii=False) if type(data)!=str else data)+'\n\n').encode());self.wfile.flush()
  try:
   for item in self.server.next(obj):
    if item is None:return
    if type(item)==float:time.sleep(item)
    else:write(dict(choices=[dict(delta={'content':item},finish_reason=None)]))
   write(dict(choices=[dict(delta={},finish_reason="stop")]))
   write('[DONE]')
  except (BrokenPipeError,ConnectionResetError):pass
class Server(ThreadingHTTPServer):
 allow_reuse_address=True
@contextlib.contextmanager
def fixture():
 with Server(('127.0.0.1',18186),Fixture) as s:
  s.posts=[]
  s.next=lambda obj:['Xin chào.']
  t=threading.Thread(target=s.serve_forever,daemon=True);t.start()
  try:yield s
  finally:s.shutdown();t.join()
