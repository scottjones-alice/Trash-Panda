"""Emit TPA1 with transparent skip runs and little endian RGB565 literals."""
import json,struct,sys,itertools
from pathlib import Path
from PIL import Image
source=Path(__file__).resolve().parents[1]/'mobile/poses'
with open(sys.argv[1],'wb') as out:
    out.write(b'TPA1')
    for clip in json.loads((source/'clips.json').read_text()):
        sheet=Image.open(source/(clip['name']+'.png'))
        for i in range(0,30,2):
            x,y=i%6*320,i//6*240
            pixels=sheet.crop((x,y,x+320,y+240)).resize((160,120),Image.Resampling.LANCZOS)
            packet=bytearray()
            for skip,group in itertools.groupby(pixels.getdata(),lambda p:p[3]<128):
                run=list(group)
                for start in range(0,len(run),128):
                    span=run[start:start+128]
                    packet.append((128 if skip else 0)+len(span)-1)
                    if not skip:
                        for r,g,b,_ in span:
                            packet.extend(struct.pack('<H',(r>>3)<<11|(g>>2)<<5|(b>>3)))
            out.write(struct.pack('<I',len(packet)))
            out.write(packet)
