"""Desktop gait and transition review using the production pose order."""
from PIL import Image
from pathlib import Path
import subprocess
import json

base = Path(__file__).resolve().parents[1]
clips = json.loads((base / 'mobile/poses/clips.json').read_text())
clips += [dict(name='wake',ms=90), dict(name='turn',ms=30)]
cmd = ['ffmpeg', '-loglevel', 'error', '-y', '-f', 'rawvideo', '-pix_fmt', 'rgb24',
       '-s', '560x320', '-r', '30', '-i', '-', '-pix_fmt', 'yuv420p', '-crf', '16',
       '-movflags', '+faststart', str(base/'docs/motion.mp4')]
x, left = 120, False
with subprocess.Popen(cmd, stdin=subprocess.PIPE) as proc:
    for i in [0,8,9,1,16,4,16,1,5,11,12,13,14,3,7,10,15,2,6]:
        clip = clips[i]
        sheet = Image.open(base/'mobile/poses'/(clip['name']+'.png'))
        travel = {1:50,4:100}.get(i,0) * (-1 if left else 1)
        for frame in range(round(.9*clip['ms'])):
            j = min(29,int(frame*1000/(30*clip['ms'])))
            if i == 15:
                j = 29-j
            u = min(j,29-j)/29
            v = 5*u
            progress = (u-.1 if u>=.2 else .2*v**3*(1-.5*v))/.8
            if j>=15:
                progress = 1-progress
            a,b = j%6*320,j//6*240
            pose = sheet.crop((a,b,a+320,b+240))
            if left != (i==16 and j>=15):
                pose = pose.transpose(Image.Transpose.FLIP_LEFT_RIGHT)
            stage = Image.new('RGB',(560,320),'#d6dfdb')
            stage.paste(pose,(x+round(travel*progress),40),pose)
            proc.stdin.write(stage.tobytes())
        x += travel
        if i == 16:
            left = not left
assert proc.returncode==0
