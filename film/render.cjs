const {createCanvas,Path2D,loadImage,GlobalFonts}=require('@napi-rs/canvas'),fs=require('fs'),{once}=require('events')
const W=1920,H=1080,PI=Math.PI,TAU=PI*2,C=createCanvas(W,H),g=C.getContext('2d')
GlobalFonts.registerFromPath('Bold.ttf','Vayo')
const art=Function('return '+fs.readFileSync('../src/ui/app.js','utf8').split('const art=')[1].split('function pixel')[0])()
let im={},T=0
const clamp=(x,a=0,b=1)=>Math.min(b,Math.max(a,x)),lerp=(a,b,t)=>a+(b-a)*t,step=(x,a,b)=>clamp((x-a)/(b-a)),smooth=x=>x*x*(3-2*x),e=(x,a=0,b=1)=>smooth(step(x,a,b)),out=(x,a=0,b=1)=>1-Math.pow(1-step(x,a,b),4),sin=Math.sin,cos=Math.cos,rand=n=>{let v=sin(n*237.43+55)*7855.771;return v-Math.floor(v)}
const white='#fbf9ff',lav='#bd99ff',muted='#cfc8e3',mint='#71ffcd'
function state(fn){g.save();fn();g.restore()}
function alpha(a,fn){if(a<=0)return;state(()=>{g.globalAlpha*=clamp(a);fn()})}
function at(x,y,s,r,fn){state(()=>{g.translate(x,y);if(r)g.rotate(r);if(s!==1)g.scale(s,s);fn()})}
function grad(x,y,a,b,...colors){let v=g.createLinearGradient(x,y,a,b);colors.forEach((c,i)=>v.addColorStop(i/(colors.length-1),c));return v}
function rr(x,y,w,h,r,c,line,width=2){g.beginPath();g.roundRect(x,y,w,h,r);if(c){g.fillStyle=c;g.fill()}if(line){g.strokeStyle=line;g.lineWidth=width;g.stroke()}}
function fill(c,x=0,y=0,w=W,h=H){g.fillStyle=c;g.fillRect(x,y,w,h)}
function glow(x,y,r,col){if(r<1)return;let b=g.createRadialGradient(x,y,0,x,y,r);b.addColorStop(0,col);b.addColorStop(1,col.slice(0,7)+'00');fill(b,x-r,y-r,r*2,r*2)}
function segment(x,y,x1,y1,c,width=2){g.beginPath();g.moveTo(x,y);g.lineTo(x1,y1);g.strokeStyle=c;g.lineWidth=width;g.stroke()}
function txt(str,x,y,size,color=white,align='left',space=-.048,font='Vayo'){
 g.font=(font==='Vayo'?'800 ':'700 ')+size+'px '+font;g.letterSpacing=(size*space).toFixed(2)+'px';g.textAlign=align;g.fillStyle=color;g.textBaseline='alphabetic';g.fillText(str,x,y)
}
function rise(t,delay,str,x,y,size,col=white,align='left',track=-.05){
 const f=out(t,delay,delay+.62)
 alpha(step(t,delay,delay+.24),()=>{g.beginPath();g.rect(0,y-size*1.1,W,size*1.45);g.clip();txt(str,x,y+(size*1.12)*(1-f),size,col,align,track)})
}
function polygon(p,c,stroke){g.beginPath();p.forEach(([x,y],i)=>i?g.lineTo(x,y):g.moveTo(x,y));g.closePath();g.fillStyle=c;g.fill();if(stroke){g.lineJoin='round';g.lineWidth=.85;g.strokeStyle=c;g.stroke()}}
function spark(x,y,r,c){polygon([[x-r,y],[x-r*.21,y-r*.21],[x,y-r*1.3],[x+r*.21,y-r*.21],[x+r,y],[x+r*.21,y+r*.21],[x,y+r*1.3],[x-r*.21,y+r*.21]],c)}
function mark(x,y,size){
 at(x,y,size/48,0,()=>{
  g.translate(-24,-24)
  g.fillStyle='#8854ff';g.fill(new Path2D('M2 9h12l12 23-5 10z'))
  g.fillStyle=grad(25,4,36,39,'#fff0ff','#d5aaff','#ad79ff');g.fill(new Path2D('m18 9 6 12 6-12h13L25 43h-5l-4-8L30 9z'))
  spark(38,7,6.6,white)
 })
}
function dust(t,n=85,bright=1){
 for(let i=0;i<n;i++){
 let k=rand(i+236),x=((rand(i+8)*2020+sin(t*.72+i)*18+t*(k*3+1))%2020)-30,y=((rand(2*i+197)*1210+8000-t*(k*30+6))%1210)-60
 let s=1+6*k*k
 alpha((.36+.32*sin(i+2.6*t))*bright,()=>{if(i%14===0)spark(x,y,s*2.35,'#f5d6ff');else fill(i%4===0?'#62ebff':'#debaff',x,y,s,s)})
 }}
function space(t,tone='#6929fa',cx=1350,cy=430){
 fill('#080713');glow(cx,cy,1060,tone+'45');glow(60,1020,950,'#3c19a336');
 for(let i=-1;i<20;i++){let x=i*122+(t*11)%122;segment(x,0,x,H,'#927bfc0c',1)}
 for(let i=-1;i<11;i++){let y=i*122+(t*7)%122;segment(0,y,W,y,'#927bfc0c',1)}
 dust(t,90,.7)
}
function landscape(t,dark){
 g.drawImage(im.valley,-1085,-12,3312,1104)
 fill(grad(0,0,1850,260,'#0e0716ce','#1e10322a','#1d0a3407'))
 fill(grad(0,0,0,1080,'#10042354','#11061908','#07041dfa'))
 if(dark)fill('#09051888')
 glow(1752,456,325,'#f299ff'+(99+Math.floor(25*sin(t*4))).toString(16))
 dust(t,134)
}
function small(t,label){
 alpha(out(t,0,.4),()=>{mark(145,110,57);txt('Vayolaunch',188,124,39);if(label){segment(449,95,449,127,'#a983fa88',2);txt(label,478,121,25,'#d7c6ff','left',.115)}})
}
function cursor(x,y,t,k,sc=1){
 let a=e(t,k-.14,k)-e(t,k,k+.21),b=step(t,k,k+.42);
 at(x,y,sc*(1-a*.22),-.12,()=>{
 if(b>0&&b<1)alpha(1-b,()=>{g.beginPath();g.arc(0,0,14+b*85,0,TAU);g.lineWidth=6*(1-b)+1;g.strokeStyle=mint;g.stroke()})
 let path=new Path2D('M0 0 L6 49 L17 37 L28 57 L38 51 L26 32 L44 30 Z')
 g.lineJoin='round';g.strokeStyle='#191232';g.lineWidth=8;g.stroke(path);g.fillStyle=white;g.fill(path)})
}
function shot(key,sx,sy,sw,sh,x,y,w,r=22,frame=true){
 const h=w*sh/sw
 state(()=>{rr(x,y,w,h,r,null);g.clip();g.imageSmoothingQuality='medium';g.drawImage(im[key],sx*2,sy*2,sw*2,sh*2,x,y,w,h)})
 if(frame)rr(x,y,w,h,r,null,'#d9b6ff59',2.4)
}
function tint(c,k){
 let v=parseInt(c.slice(1),16)
 return 'rgb('+[v>>16,(v>>8)&255,v&255].map(n=>Math.round(clamp(n*k,0,255))).join(',')+')'
}
const zS=1.5,zW=1140,zH=1490
const B=createCanvas(zW,zH),bg=B.getContext('2d'),bid=bg.createImageData(zW,zH),layer=new Uint32Array(bid.data.buffer),depth=new Float32Array(zW*zH)
function raster(faces,x,y){
 const offX=Math.floor(x-zW/(2*zS)),offY=Math.floor(y-zH/(2*zS))
 layer.fill(0);depth.fill(-Infinity)
 for(const [,p,col] of faces){
 const [p0,p1,p2,p3]=p
 let x0=(p0[0]-offX)*zS-.5,y0=(p0[1]-offY)*zS-.5
 let dx1=(p1[0]-p0[0])*zS,dy1=(p1[1]-p0[1])*zS,dz1=p1[2]-p0[2],dx2=(p3[0]-p0[0])*zS,dy2=(p3[1]-p0[1])*zS,dz2=p3[2]-p0[2]
 const det=dx1*dy2-dx2*dy1
 if(Math.abs(det)<.001)continue
 const xa=Math.max(0,Math.floor(x0+Math.min(0,dx1)+Math.min(0,dx2))),xb=Math.min(zW,Math.ceil(x0+Math.max(0,dx1)+Math.max(0,dx2))+1)
 const ya=Math.max(0,Math.floor(y0+Math.min(0,dy1)+Math.min(0,dy2))),yb=Math.min(zH,Math.ceil(y0+Math.max(0,dy1)+Math.max(0,dy2))+1)
 const [r,gr,b]=col.match(/\d+/g).map(Number),rgba=((255<<24)|(b<<16)|(gr<<8)|r)>>>0
 let ud=dy2/det,vd=-dy1/det
 for(let y=ya;y<yb;y++){
 let u=((xa-x0)*dy2-(y-y0)*dx2)/det,v=((y-y0)*dx1-(xa-x0)*dy1)/det
 for(let x=xa,i=y*zW+xa;x<xb;x++,i++,u+=ud,v+=vd){
 if(u<-.00001||v<-.00001||u>1.00001||v>1.00001)continue
 const z=p0[2]+u*dz1+v*dz2
 if(z>=depth[i]){layer[i]=rgba;depth[i]=z}
 }
 }
 }
 bg.putImageData(bid,0,0);g.drawImage(B,offX,offY,zW/zS,zH/zS)
}

function mesh(x,y,scale,yaw,tilt,build,solid=false){
 let vertices=[],ca=cos(yaw),sa=sin(yaw),cb=cos(tilt),sb=sin(tilt)
 function pt(a,b,c){let z=sa*a+ca*c,v=cb*z+sb*b;return [x+scale*(ca*a-sa*c),y+scale*(cb*b-sb*z),v]}
 function cube(a,b,c,w,h,d,col,faceOnly=false){
 let p=[];for(let i=0;i<8;i++)p.push(pt(a+w*((i&1)-.5),b+h*((i>>1&1)-.5),c+d*((i>>2)-.5)))
 const face=(ids,light)=>{let f=ids.map(i=>p[i]);vertices.push([f.reduce((s,p)=>s+p[2],0)/4,f,tint(col,light)])}
 if(ca>0)face([4,5,7,6],.86+.14*ca);else face([1,0,2,3],.93)
 if(!faceOnly){if(sa>0)face([1,3,7,5],.53+.26*sa);else face([0,2,6,4],.66-.18*sa)
 if(sb<0)face([0,1,5,4],1.22);else face([2,3,7,6],.48)}
 }
 build(cube)
 if(solid){raster(vertices,x,y);return}
 vertices.sort((a,b)=>a[0]-b[0]);for(let [,f,c] of vertices)polygon(f,c,true)
}
function popIcon(i,x,y,s,r,tilt,t){
 const a=art[i]
 glow(x,y,s*.95,a[1]+'55')
 mesh(x,y,s/16,r,tilt,cube=>{
 a[4].forEach((row,j)=>[...row].forEach((m,k)=>{if(m!='0'){let h=1.6+Number(m)*.34;cube(k-7.5,j-7.5,0,1,1,h,a[Number(m)-1])}}))
 })
}
function miniBlocks(t,amp=1){
 for(let i=0;i<18;i++){
 let sz=15+rand(32+i)*54,k=t*(.35+rand(78+i)*.4)+i*73
 let x=(i%2===0?160:1750)+180*sin(k*.65),y=(i*144+pos(-45*t,1260))%1260-110;
 alpha(amp*(.3+rand(i+55)*.5),()=>mesh(x,y,sz,k,-.4+.22*cos(t+i),cube=>cube(0,0,0,1,1,1,['#da9cff','#7341df','#7399fa'][i%3])))
 }}
function pos(n,d){return (n%d+d)%d}
function logo(t,end){
 landscape(T,true)
 glow(940,500,680,'#8a47f050')
 let open=end?1:e(t,.32,1.01)
 const swell=end?out(t,-.28,.31):out(t,-.04,.47)
 const bx=960-(end?0:4)-open*(end?560:520)
 const by=end?310:500
 const top=end?306:491
 const z=1+sin(t*1.25)*.017
 miniBlocks(T,.75)
 at(960,top,z,0,()=>{
 if(!end)alpha(1-open,()=>{
 for(let i=0;i<120;i++){
 let r=rand(i*17)*800+260,angle=i*4.371+t*.1
 const spread=1-step(t,0,.82)
 r*=.7+spread*1.8
 let v=320*spread*spread
 segment(cos(angle)*r,sin(angle)*r,cos(angle)*(r+v),sin(angle)*(r+v),'#dabaff7a',2+rand(i)*4)
 }})
 const x=bx-960
 if(open>0)state(()=>{g.beginPath();g.rect(x+95,-200,1500,440);g.clip()
 let tx=x+123-(1-open)*917
 const size=end?175:166
 txt('Vayolaunch',tx,55,size,grad(tx,0,tx+940,0,white,'#f5edff','#c6a2ff'),'left',-.069)})
 glow(x,-5,410,'#b061ff56')
 mark(x,by-top,(end?224:lerp(365,213,open))*(.45+.55*swell))
 })
 if(!end){
 alpha(e(t,.5,1.04),()=>txt('MINECRAFT   /   JAVA EDITION',960,681-24*open,34,'#e1d6ff','center',.19))
 alpha(Math.max(0,1-Math.abs(t-.34)/.22)*.45,()=>glow(960,491,620,'#ffe9ff'))
 }else{
 rise(t,-.12,'Исходный код и релизы',960,543,68,white,'center')
 const a=out(t,-.07,.42)
 alpha(e(t,-.07,.23),()=>{
 const y=722+60*(1-a)
 rr(264,y-92,1392,160,40,'#140c2bf2','#c998ffac',3)
 const x=363
 at(x,y-12,1,0,()=>{
 segment(-16,-32,-16,28,lav,7)
 g.beginPath();g.moveTo(-16,14);g.bezierCurveTo(-16,-6,20,13,20,-18);g.strokeStyle=lav;g.lineWidth=7;g.stroke()
 for(const [u,v] of [[-16,-32],[-16,28],[20,-26]]){g.beginPath();g.arc(u,v,10,0,TAU);g.fillStyle='#160d2c';g.fill();g.strokeStyle=white;g.lineWidth=6;g.stroke()}
 })
 txt('github.com/Vayolauncher/launcher',1008,y+12,69,white,'center',-.032)
 })
 
 }
}
function home(t){
 space(t)
 let z=lerp(2.2,1.14,out(t,0,1.04))+.08*e(t,1.18,2)
 let px=lerp(495,640,out(t,0,1.08)),py=lerp(316,420,out(t,0,1.1))
 let x=960-px*z,y=540-py*z+13*sin(t*1.53)
 shot('home',0,0,1280,840,x,y,1280*z,24)
 let k=e(t,.63,1.74)
 let ax=lerp(390,1170,k),ay=lerp(322,450,k)-140*sin(k*PI)
 alpha(e(t,.2,.6),()=>cursor(x+ax*z,y+ay*z,t,1.78))
}
function versions(t){
 space(T);small(t,'ВЕРСИИ')
 const f=out(t,-.11,1.55)
 let n=Math.max(1,Math.round(936*f))
 rise(t,-.18,''+n,107,529,300,grad(0,296,0,532,'#fffaff','#bb88ff'))
 rise(t,.07,'версий игры',122,658,104)
 let chip=['Vanilla','Fabric','Forge'],x=123
 for(let i=0;i<3;i++){let start=.42+i*.18,h=out(t,start,start+.56),active=i===2&&t>1.61,w=[200,186,174][i]
 alpha(h,()=>{let y=735+55*(1-h);rr(x,y,w,82,20,active?'#8853f2':'#241b3d',active?'#ba9cff':'#483569');txt(chip[i],x+w/2,y+54,37,active?white:'#e1d2ff','center',-.02)})
 x+=w+18}
 const sc=1.31+.035*t,x0=1365+460*(1-out(t,-.21,.54)),y0=540+12*sin(t*1.8)
 glow(x0,y0,600,'#8451fa53')
 at(x0,y0,sc,0,()=>{
 shot(t<1.6?'all':'forge',342,101,596,638,-298,-319,596,21)
 let a=e(t,.56,1.53),b=e(t,1.65,2.52),c=e(t,2.69,3.54)
 let x=-30+254*a-213*b+164*c,y=67-300*a+295*b+210*c
 if(t>1.62)alpha(e(t,1.62,1.86)*(1-e(t,2.63,2.97)),()=>rr(-264,38,528,44,10,null,'#c7a8ff',2.3))
 alpha(e(t,.25,.58),()=>cursor(x,y,t,t<2.1?1.57:t<3?2.54:3.64,.72))
 })
}
function additions(t){
 space(T,'#732cec',950,545)
 small(t,'КАТАЛОГ')
 let f=out(t,-.12,.66)
 rise(t,-.11,'Что добавим в игру?',960,296,100,white,'center')
 let offset=0
 const names=['Моды','Ресурс-паки','Шейдеры','Сборки']
 const active=Math.min(3,Math.max(0,Math.floor(t/.69)))
 for(let i=0;i<4;i++){
 let h=out(t,.02+i*.105,.76+i*.105),l=e(t,.69*i-.15,.69*i+.07)*(1-e(t,.69*i+.49,.69*i+.83))
 let x=332+i*420,y=550+(1-h)*370+sin(t*3+i*1.352)*17-20*l
 alpha(h,()=>{
 popIcon(i,x,y,(214+34*l)*(.63+.37*h),-.42+.46*sin(t*1.75+i*.85)+1.4*(1-h),-.24+.14*cos(t*2.7+i),t)
 txt(names[i],x,767+100*(1-h),52,l>.28?art[i][2]:white,'center',-.039)
 })
 }
 alpha(e(t,1.42,1.93),()=>{
 const y=904+40*(1-out(t,1.34,2.1))
 let x=451
 segment(x-12,y-11,x+1,y+2,mint,6);segment(x+1,y+2,x+27,y-27,mint,6)
 txt('Зависимости модов установятся сами',x+55,y,46,'#ded4fc','left',-.03)
 })
}
function bot(x,y,size,rot,t,palette){
 const [dark,base,light,hi,visor]=palette
 const ink='#161429',black='#0c1022',boot='#2b2745',frost='#f5fbff'
 mesh(x,y,size,rot,-.1+.05*sin(1.65*t),cube=>{
 const b=(a,z,w,h,d,c,depth=0)=>cube(a,z,depth,w,h,d,c)
 // Helmet with earcups, tinted glass, an animated LED face and a scarf.
 b(0,-9,10,8,7.8,dark)
 b(0,-13,8,1.3,7,base)
 b(0,-13.6,6,.45,5.5,light)
 b(0,-11.55,9.7,1.6,1,base,4)
 b(0,-9.04,8,4.4,1.32,ink,4)
 b(0,-9.08,7.2,3.55,.45,black,4.73)
 b(-1.6,-10.65,3,.17,.18,hi,5.02)
 b(-2.87,-10.28,.6,.35,.17,hi,5)
 const blink=.3+.7*clamp(Math.abs(t-1.11)*14)
 for(let sign of [-1,1]){
 b(sign*5.25,-8.7,1.7,4.1,4,base)
 b(sign*6.04,-8.7,.45,2.7,3.1,light)
 b(sign*4.48,-9.2,1.19,7.25,1.3,base,3.95)
 b(sign*4.48,-10.6,1.19,2.8,1.35,light,3.98)
 b(sign*1.68,-8.98,1.1,1.76*blink,.28,visor,5.13)
 b(sign*1.68,-9.42,.78,.62*blink,.18,frost,5.31)
 b(sign*3.1,-6.5,.9,.42,.3,light,4.25)
 }
 b(-2.5,-11.93,2.9,.45,.65,hi,4.55)
 b(0,-5,8,1.4,6.6,visor)
 b(0,-3.96,7.9,.8,6.2,light)
 b(0,-.17,7.8,7.55,5.5,base)
 b(0,-.6,4.75,6.6,.62,dark,2.82)
 b(0,-.2,2.59,.67,.25,hi,3.24)
 b(0,-.2,.69,2.58,.27,hi,3.24)
 b(0,-.2,.65,.7,.25,frost,3.43)
 b(0,-.47,6.25,6.7,2.6,ink,-3.4)
 b(0,-1.7,5.12,2.1,2.5,light,-3.85)
 b(0,3.13,8.1,1.51,5.65,boot)
 b(0,3.1,2,1.12,.65,hi,3.04)
 for(let sign of [-1,1]){
 let a=sign*5.65,dy=.55*sign*sin(t*3.35),z=sign*.76*cos(t*3)
 b(a,-1.1+dy,3.15,5.4,4.6,dark,z)
 b(a,-2.14+dy,3.43,3.3,4.95,base,z)
 b(a,-3.3+dy,3.43,.93,5.03,light,z)
 b(a,1.55+dy,3.26,1.34,4.8,light,z)
 b(a,2.95+dy,2.98,1.76,4.29,boot,z)
 b(a,3.95+dy,2.77,.57,4.18,ink,z)
 let ax=sign*2.08,dz=-sign*.35*cos(t*3)
 b(ax,6.72,3.69,6.08,4.38,ink,dz)
 b(ax,6.18,2.6,1.98,.63,boot,dz+2.01)
 b(ax,10.03,3.89,3.42,5.08,dark,dz+.37)
 b(ax,9.05,3.99,1.8,5.14,base,dz+.38)
 b(ax,11.38,4,1.14,5.5,light,dz+.59)
 b(ax,10.48,3.8,.78,1.03,boot,dz+2.84)
 }
 },true)
}
function skins(t){
 space(T,'#a341e3',1310,468);small(t,'СКИНЫ')
 rise(t,.02,'Твой ник.',118,441,135,white)
 rise(t,.16,'Твой скин.',118,599,135,lav)
 alpha(e(t,.23,.7),()=>{
 let y=741+50*(1-out(t,.23,.87))
 g.drawImage(im.shirt,117,y-72,90,90);txt('Ely.by',227,y,76)
 })
 const x=1365+412*(1-out(t,-.1,.77)),y=509+14*sin(t*3.44),k=e(t,1.4,2.52)
 let a=-.28+.57*sin(1.54*t)-TAU*k
 const palette=[['#462586','#8047ed','#bb92ff','#f2dfff','#6dfae8'],['#1d4565','#148994','#60edc5','#edfff6','#ffc977']]
 glow(x,510,591,k<.5?'#b471ff55':'#5defcb3b')
 for(let j=0;j<4;j++){
 g.beginPath();g.ellipse(x,918+j*5,275+j*23,40+j*4,0,0,TAU)
 g.strokeStyle=j?'#b087ff47':'#d7caffb0';g.lineWidth=j?1.4:3;g.stroke()
 }
 for(let i=0;i<20;i++){
 let a=T*(i%2?.91:-.75)+i*4.613
 let r=305+rand(i+676)*82,X=x+cos(a)*r,Y=493+sin(a)*420
 mesh(X,Y,7+14*rand(i),a,-.4,c=>c(0,0,0,1,1,1,i%3?'#ac6eff':'#71ffda'))
 }
 const py=lerp(1060,-120,e(t,1.57,2.32))
 for(let i=0;i<2;i++)state(()=>{
 if((i==0&&py<5)||(i==1&&py>1010))return;
 g.beginPath();g.rect(0,i===0?0:py,W,i===0?Math.max(0,py):Math.max(0,H-py));g.clip();bot(x,y,29.8+1.5*sin(t*.9),a,t,palette[i])
 })
 if(py>20&&py<990){glow(x,py,300,'#5fffee73');fill(grad(x-330,py,x+330,py,'#65ffe200','#e9ffff','#65ffe200'),x-330,py,660,6)}
}
function friends(t){
 space(T,'#5336ee',1000,482)
 small(t,'ДРУЗЬЯ')
 const s=e(t,2.63,3.19),d=e(t,4.49,5.12)
 const titles=['Играй с другом','Найди по нику','Пригласи в мир']
 const i=t<2.88?0:t<4.8?1:2
 rise(t,[0,2.835,4.74][i],titles[i],115,315,99)
 alpha(e(t,.24,.64),()=>{
 let a=1-e(t,2.4,2.88)
 if(a>0)alpha(a,()=>txt('LAN+   /   БЕЗ VPN',1782,300,35,mint,'right',.054))
 if(i===1)txt('Включите видимость',1782,306,39,lav,'right',-.026)
 if(i===2)txt('Через LAN+',1782,306,39,lav,'right',-.026)
 })
 let intro=out(t,-.03,.72),wide=1-s+d
 const x=lerp(170,108,wide),w=lerp(1580,1704,wide),y=390+370*(1-intro)
 if(t<2.9||t>=4.8){
 let z=lerp(.988,1.045,step(t,0,6))
 at(960,y+255,z,0,()=>{
 shot('friends',263,96,979,296,-835,-253,1670,33)
 const mouse=e(t,.51,1.78)
 if(t<2.9)alpha(e(t,.45,.84),()=>cursor(-703+mouse*276,-71+mouse*134-76*sin(PI*mouse),t,1.85,1.04))
 else{
 const h=e(t,4.81,5.41)
 cursor(-158-386*h,-69+231*h,t,5.53,1.14)
 }
 })
 }else{
 const h=e(t,2.92,3.33)
 at(x+35*(1-h),y-23,1,0,()=>{
 shot('friends',263,409,458,264,0,0,1056,32)
 const m=e(t,3.08,3.92)
 cursor(292+580*m,401-146*m-102*sin(m*PI),t,4,1.1)
 g.drawImage(im.duo,1164,76+18*sin(T*3),317,317)
 txt('Vayolaunch',1310,484,49,lav,'center')
 })
 }
 if(t<2.88||t>=4.8)alpha(e(t,.1,.76),()=>txt('1.20.1   Forge и Fabric      •      1.21.1   Fabric',960,1006,39,'#dcd0ff','center',-.015))
}
function site(t){
 space(T,'#4535bc')
 let z=1.09+.1*out(t,0,1)+.72*e(t,1.19,2.37)
 let x=lerp(960-z*720,-40,e(t,1.19,2.37)),y=lerp(540-z*410,-224,e(t,1.19,2.37))
 at(x,y,z,0,()=>{
 shot('site',0,0,1440,804,0,0,1440,20)
 let m=e(t,1.5,2.98)
 alpha(e(t,.71,1.44),()=>cursor(690-410*m,336+180*m-52*sin(m*PI),t,3.08,.83))
 })
}
function transition(t,k,mode){
 const f=step(t,k-.25,k+.28);if(f===0||f===1)return
 if(mode===1){
 alpha(.48*Math.pow(1-Math.abs(2*f-1),2),()=>fill('#e2d6ff'))
 return
 }
 const a=mode===2?-1:1
 state(()=>{
 if(a===-1){g.translate(W,0);g.scale(-1,1)}
 for(let j=0;j<12;j++){
 let delay=rand(j+58)*.1
 let r=clamp((f-delay)/.88)
 let l=lerp(-2440,W+120,smooth(r)),b=lerp(-60,W+2440,smooth(r))
 const y=j*90
 fill('#9158f8',l,y,b-l,91);fill('#c19bff',b-120,y,120,91);fill('#3a1977',l,y,181,91)
 fill('#c9a9fc',b+24,y+31,28,28)
 }
 })
}
function frame(t){
 T=t;g.resetTransform();g.globalAlpha=1;g.imageSmoothingEnabled=true;g.imageSmoothingQuality='medium'
 if(t<2)logo(t,false)
 else if(t<4)home(t-2)
 else if(t<8)versions(t-4)
 else if(t<12)additions(t-8)
 else if(t<16)skins(t-12)
 else if(t<22)friends(t-16)
 else if(t<26)site(t-22)
 else logo(t-26,true)
 for(let [k,m] of [[2,1],[4,0],[8,1],[12,2],[16,1],[18.9,1],[20.8,1],[22,0],[26,1]])transition(t,k,m)
 alpha(1-e(t,0,.14)+e(t,28.64,29),()=>fill('#080610'))
}
function cover(){
 T=2.48;landscape(T,false)
 fill(grad(0,0,1800,0,'#09051ef6','#15083798','#210c4722'))
 glow(1340,520,605,'#bb74ff73')
 for(let j=0;j<3;j++){
 g.beginPath();g.ellipse(1390,996+j*9,342+j*33,53+j*5,0,0,TAU);g.strokeStyle=j?'#b487ff61':'#eecaffb0';g.lineWidth=j?3:6;g.stroke()
 }
 bot(1384,556,33,-.46,.75,['#462586','#8047ed','#bb92ff','#f2dfff','#6dfae8'])
 mark(157,186,149);txt('Vayolaunch',255,219,107,white,'left',-.062)
 txt('936',82,641,433,grad(0,325,0,638,'#ffffff','#efeaff','#d6b3ff'),'left',-.065)
 txt('ВЕРСИЙ',108,885,208,grad(75,720,635,895,'#e4beff','#aa7bff'),'left',-.055)
 popIcon(0,1007,423,162,-.52,-.32,T);popIcon(2,1754,793,168,.32,-.44,T);popIcon(1,1050,770,125,.53,-.42,T)
 for(const [x,y,z] of [[1695,219,22],[888,596,20],[978,625,9],[488,74,13],[498,960,14],[1092,286,13],[1662,937,11]])spark(x,y,z,'#efe0ff')
 fs.writeFileSync('../Vayolaunch-Cover.jpg',C.toBuffer('image/jpeg',96))
}

async function run(){
 for(const n of ['all','home','friends','forge','site'])im[n]=await loadImage(n+'.png')
 im.valley=await loadImage('../website/dist/valley.png')
 for(const n of ['shirt','duo'])im[n]=await loadImage(Buffer.from(fs.readFileSync('../website/dist/'+n+'.svg','utf8').replace('<svg ','<svg width="512" height="512" ')))
 if(process.argv[2]==="cover"){cover();return}
 let [mode,...args]=process.argv.slice(2)
 if(mode==='preview'){
 for(let n of args){frame(+n);fs.writeFileSync('still'+n+'.jpg',C.toBuffer('image/jpeg',96))}
 }else if(mode==='render'){
 for(let n=+args[0];n<+args[1];n++){frame(n/30);if(!process.stdout.write(C.data()))await once(process.stdout,'drain')}
 }
}
run().catch(e=>{console.error(e);process.exit(1)})
