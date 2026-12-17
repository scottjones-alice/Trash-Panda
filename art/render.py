"""Build the shared RGBA atlases from the 3D rig with a 3x supersampled raster."""
from pathlib import Path
from subprocess import Popen, PIPE, run
from tempfile import TemporaryDirectory
from PIL import Image
import json

root = Path(__file__).resolve().parents[1]
out = root / 'mobile' / 'poses'
out.mkdir(exist_ok=True)
actions = 'idle walk sleep pet run sit wake stretch look sniff breathe scratch eat rummage play'.split()
periods = [120,45,160,65,28,110,90,95,100,80,150,68,86,70,67]
with TemporaryDirectory() as tmp:
    binary = Path(tmp)/'rig'
    run(['g++','-std=c++17','-O3',str(root/'art/rig.cpp'),'-o',str(binary)],check=True)
    preview=Image.new('RGB',(960,1200),'#d6dfdb')
    for i,name in enumerate(actions+['turn']):
        sheet=Image.new('RGBA',(1920,1200))
        with Popen([str(binary),str(i),'30'],stdout=PIPE) as proc:
            for j in range(30):
                frame=Image.frombytes('RGBA',(960,720),proc.stdout.read(960*720*4)).resize((320,240),Image.Resampling.LANCZOS)
                sheet.paste(frame,(320*(j%6),240*(j//6)))
                if i<15 and j==(7 if i in [1,4,8] else 15):
                    preview.paste(frame,(i%3*320,i//3*240),frame)
            assert proc.wait()==0
        sheet.save(out/(name+'.png'),compress_level=3)
        print(name,flush=True)
    preview.save(root/'docs/poses.png')
    (out/'index.js').write_text('export default [\n'+''.join(f"  require(\'./{name}.png\'),\n" for name in actions)+'];\n')
    (out/'clips.json').write_text(json.dumps([dict(name=n,ms=m) for n,m in zip(actions,periods)],indent=2)+'\n')
