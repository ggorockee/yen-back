"""Google Ads 앱 캠페인용 광고 동영상(10초)과 이미지를 만든다 (2026-12-07).

스토어 스크린샷(build/store_assets/play/01_calculator.png, 04_trip.png)과 앱 아이콘으로 장면을 그려
ffmpeg(imageio-ffmpeg에 포함)으로 MP4를 만든다. 매장 이름이 보이는 화면(02·03)은 상표 문제로 쓰지 않는다.

실행 (mobile 폴더에서):
  uv run --with pillow --with imageio-ffmpeg python scripts/ad_assets.py stills   # 이미지 6장 + 미리보기
  uv run --with pillow --with imageio-ffmpeg python scripts/ad_assets.py video    # 세로·정사각·가로 동영상
  uv run --with pillow --with imageio-ffmpeg python scripts/ad_assets.py video_b  # 두 번째 가로 동영상
결과는 build/ad_assets/ (커밋하지 않음). 업로드는 Google Ads 애셋 라이브러리 → 업로드 → "내 동영상 광고 저장 채널".
"""
import subprocess, sys, math
from PIL import Image, ImageDraw, ImageFont, ImageFilter
import imageio_ffmpeg
import os
M=os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT=os.path.join(M,"build","ad_assets")
FONT="/System/Library/Fonts/AppleSDGothicNeo.ttc"
def F(sz,b=True): return ImageFont.truetype(FONT,int(sz),index=6 if b else 2)
RED=(215,38,61); DRED=(150,20,40); BG=(253,246,246); INK=(60,30,34); WHITE=(255,255,255)
icon=Image.open(f"{M}/assets/icon/app_icon.png").convert("RGBA")
shots={k:Image.open(f"{M}/build/store_assets/play/{k}.png").convert("RGB") for k in ["01_calculator","04_trip"]}
def ease(x): x=max(0,min(1,x)); return 1-(1-x)**3
def ctext(d,W,y,t,f,fill):
    d.text(((W-d.textlength(t,font=f))/2,y),t,font=f,fill=fill)
def rounded(img,r):
    m=Image.new("L",img.size,0); ImageDraw.Draw(m).rounded_rectangle([0,0,img.size[0]-1,img.size[1]-1],radius=r,fill=255); return m
def paste_shadowed(base,img,xy,r):
    w,h=img.size; pad=60
    sh=Image.new("RGBA",(w+2*pad,h+2*pad),(0,0,0,0))
    ImageDraw.Draw(sh).rounded_rectangle([pad,pad+16,pad+w,pad+h+16],radius=r,fill=(80,20,30,70))
    sh=sh.filter(ImageFilter.GaussianBlur(24)); base.paste(sh,(xy[0]-pad,xy[1]-pad),sh)
    base.paste(img,xy,rounded(img,r))
def paste_icon(base,size,xy,ring=False):
    ic=icon.resize((size,size),Image.LANCZOS)
    if ring:
        d=ImageDraw.Draw(base); d.rounded_rectangle([xy[0]-8,xy[1]-8,xy[0]+size+8,xy[1]+size+8],radius=size*0.24,fill=WHITE)
    base.paste(ic,xy,rounded(ic,int(size*0.22)))
def phone(key,h):
    s=shots[key]; w=round(s.width*h/s.height); return s.resize((w,h),Image.LANCZOS)

def scene_red(W,H,p,lines,sub,badge=None,big_icon=True):
    im=Image.new("RGB",(W,H),RED); d=ImageDraw.Draw(im)
    u=min(W,H); horiz=W/H>1.3
    a=ease(p*3)
    isz=int(u*(0.26 if not horiz else 0.30))
    fs=u*(0.085 if not horiz else 0.08); ss=u*0.042
    blockh=isz+u*0.07+len(lines)*fs*1.25+(u*0.03+len(sub)*ss*1.35 if sub else 0)+(u*0.12 if badge else 0)
    y0=(H-blockh)/2+ (1-a)*u*0.05
    paste_icon(im,isz,(int((W-isz)/2),int(y0)),ring=True)
    y=y0+isz+u*0.07
    for t in lines: ctext(d,W,y,t,F(fs),WHITE); y+=fs*1.25
    y+=u*0.03
    for t in sub: ctext(d,W,y,t,F(ss,False),(255,226,230)); y+=ss*1.35
    if badge:
        bf=F(u*0.045); tw=d.textlength(badge,font=bf); bh=u*0.09; y+=u*0.03
        d.rounded_rectangle([(W-tw)/2-u*0.06,y,(W+tw)/2+u*0.06,y+bh],radius=bh/2,fill=WHITE)
        ctext(d,W,y+(bh-u*0.045)/2-u*0.008,badge,bf,RED)
    return im

def scene_phone(W,H,p,key,title,sub):
    im=Image.new("RGB",(W,H),BG); d=ImageDraw.Draw(im)
    u=min(W,H); horiz=W/H>1.3; a=ease(p*2.2)
    if horiz:
        ph=phone(key,int(H*1.02)); x=int(W*0.60); y=int(H*0.10+(1-a)*H*0.4)
        crop=ph.crop((0,0,ph.width,min(ph.height,H-y+40)))
        paste_shadowed(im,crop,(x,y),36)
        fs=H*0.085; tx=int(W*0.07); ty=H*0.30
        d.rounded_rectangle([tx,ty-H*0.12,tx+H*0.17,ty-H*0.06],radius=H*0.03,fill=RED)
        d.text((tx+H*0.03,ty-H*0.115),"돌려받엔",font=F(H*0.035),fill=WHITE)
        for t in title: d.text((tx,ty),t,font=F(fs),fill=INK); ty+=fs*1.25
        ty+=H*0.03
        for t in sub: d.text((tx,ty),t,font=F(H*0.042,False),fill=(120,80,84)); ty+=H*0.06
    else:
        fs=W*(0.082 if H/W>1.4 else 0.072); ty=H*(0.07 if H/W>1.4 else 0.06)
        for t in title: ctext(d,W,ty,t,F(fs),INK); ty+=fs*1.22
        ty+=W*0.015
        for t in sub: ctext(d,W,ty,t,F(W*0.040,False),(120,80,84)); ty+=W*0.055
        top=int(ty+W*0.05+(1-a)*H*0.35)
        pw=int(W*(0.70 if H/W>1.4 else 0.62)); s=shots[key]; ph=s.resize((pw,round(s.height*pw/s.width)),Image.LANCZOS)
        crop=ph.crop((0,0,pw,min(ph.height,H-top+60)))
        paste_shadowed(im,crop,((W-pw)//2,top),40)
    return im

SC=[
 (2.6, lambda W,H,p: scene_red(W,H,p,["일본 면세가","바뀌었어요"],["매장에서 세금까지 내고","출국할 때 세관 확인을 받아야 돌려받아요"])),
 (2.6, lambda W,H,p: scene_phone(W,H,p,"01_calculator",["엔화 가격을","원화로 바로 계산"],["세전가·소비세·원화가 한 번에"])),
 (2.6, lambda W,H,p: scene_phone(W,H,p,"04_trip",["예상 환급액과","출국 D-day를 한눈에"],["면세한도 800달러 진행률까지"])),
 (2.2, lambda W,H,p: scene_red(W,H,p,["돌려받엔"],["일본 면세 환급 계산기"],badge="지금 설치하기")),
]
def frame(W,H,t):
    acc=0
    for i,(dur,fn) in enumerate(SC):
        if t<acc+dur or i==len(SC)-1:
            cur=fn(W,H,(t-acc)/dur)
            fade=0.3
            if i>0 and t-acc<fade:
                pd,pf=SC[i-1]; prev=pf(W,H,1.0)
                cur=Image.blend(prev,cur,(t-acc)/fade)
            return cur
        acc+=dur
def video(W,H,name,fps=30):
    total=sum(s[0] for s in SC)
    exe=imageio_ffmpeg.get_ffmpeg_exe()
    cmd=[exe,"-y","-loglevel","error","-f","rawvideo","-pix_fmt","rgb24","-s",f"{W}x{H}","-r",str(fps),"-i","-",
         "-f","lavfi","-i","anullsrc=r=44100:cl=stereo","-shortest","-c:v","libx264","-pix_fmt","yuv420p","-crf","18",
         "-c:a","aac","-b:a","64k","-movflags","+faststart",f"{OUT}/{name}"]
    pr=subprocess.Popen(cmd,stdin=subprocess.PIPE)
    for i in range(int(total*fps)):
        pr.stdin.write(frame(W,H,i/fps).tobytes())
    pr.stdin.close(); pr.wait(); print(name,pr.returncode)
SC_B=[
 (2.6, lambda W,H,p: scene_phone(W,H,p,"04_trip",["돌려받을 금액,","미리 알고 쇼핑하세요"],["면세 대상 매장의 최대 예상 환급액"])),
 (2.6, lambda W,H,p: scene_phone(W,H,p,"01_calculator",["세금 포함 가격도","원화로 바로 확인"],["10%·8% 식품 세율 모두 계산"])),
 (2.6, lambda W,H,p: scene_red(W,H,p,["출국 전날·당일","세관 확인 알림"],["바뀐 리펀드 방식, 놓치지 마세요"])),
 (2.2, lambda W,H,p: scene_red(W,H,p,["돌려받엔"],["일본 면세 환급 계산기"],badge="지금 설치하기")),
]

if __name__=="__main__":
    os.makedirs(OUT,exist_ok=True)
    if sys.argv[1]=="stills":
        for W,H in [(1080,1920),(1080,1080),(1920,1080)]:
            row=[SC[i][1](W,H,1.0) for i in range(4)]
            sc=360/H; o=Image.new("RGB",(int(sum(r.width*sc for r in row))+30,360),"white"); x=0
            for r in row: o.paste(r.resize((int(r.width*sc),360)),(x,0)); x+=int(r.width*sc)+10
            o.save(f"{OUT}/preview_{W}x{H}.png")
        # 광고 이미지 6장
        for (W,H),i,n in [((1200,628),1,"calc"),((1200,628),2,"trip"),((1200,1200),1,"calc"),((1200,1200),0,"change"),((1200,1500),2,"trip"),((1200,1500),3,"brand")]:
            SC[i][1](W,H,1.0).save(f"{OUT}/yb_{n}_{W}x{H}.png",optimize=True)
    elif sys.argv[1]=="video_b":
        SC[:]=SC_B
        video(1920,1080,"yb_horizontal_b.mp4")
    else:
        for W,H,n in [(1080,1920,"yb_vertical.mp4"),(1080,1080,"yb_square.mp4"),(1920,1080,"yb_horizontal.mp4")]: video(W,H,n)
