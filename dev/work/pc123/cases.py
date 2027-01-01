"""Use the same launch path and controls as the 1.2.2 tests. Select by key."""
from p1 import *
kind,model,*keys=sys.argv[1:]
if keys:
 orig=buildcases()
 cases=[next(c for c in orig if c['key']==k) for k in keys]
 run.__globals__['buildcases']=lambda:cases
run(model,'standard',kind)
