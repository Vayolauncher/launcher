'use strict';
const $=q=>document.querySelector(q),all=q=>document.querySelectorAll(q);
const menu=$('#menu'),links=$('#links');
function nav(on){links.classList.toggle('open',on);menu.setAttribute('aria-expanded',String(on))}
menu.onclick=()=>nav(!links.classList.contains('open'));
document.addEventListener('click',e=>{if(!menu.contains(e.target))nav(false)});
document.addEventListener('keydown',e=>{if(e.key==='Escape')nav(false)});
function target(){if(location.hash==='#skins')$('#skins').open=true}
addEventListener('hashchange',target);target();
$('a[href="#skins"]').onclick=()=>$('#skins').open=true;
const gallery=$('#gallery'),slides=[
 ['home.png','Главное окно Vayolaunch'],
 ['forge.png','Выбор версии и загрузчика'],
 ['friends.png','Друзья и комнаты LAN+'],
 ['library.png','Библиотека дополнений и миров']
];
let slide=0;
function select(n){
 slide=(n+slides.length)%slides.length;
 $('#shot').src=slides[slide][0];$('#shot').alt=$('#caption').textContent=slides[slide][1];
 all('#dots button').forEach((el,i)=>{el.classList.toggle('current',i===slide);el.setAttribute('aria-pressed',String(i===slide))})
}
slides.forEach(([file,title],i)=>{const b=document.createElement('button');b.setAttribute('aria-label',title);b.onclick=()=>select(i);$('#dots').append(b)});
all('.tour,[data-slide]').forEach(b=>b.onclick=()=>{select(Number(b.dataset.slide||0));gallery.showModal()});
$('#back').onclick=()=>select(slide-1);$('#forward').onclick=()=>select(slide+1);
$('#close').onclick=()=>gallery.close();
gallery.onclick=e=>{if(e.target===gallery)gallery.close()};
gallery.onkeydown=e=>{if(e.key==='ArrowRight')select(slide+1);if(e.key==='ArrowLeft')select(slide-1)};
let touch;
gallery.addEventListener('touchstart',e=>touch=e.changedTouches[0].clientX,{passive:true});
gallery.addEventListener('touchend',e=>{const diff=touch-e.changedTouches[0].clientX;if(Math.abs(diff)>60)select(slide+Math.sign(diff))},{passive:true});
const labels={release:'Релиз',snapshot:'Снапшот',old_alpha:'Альфа',old_beta:'Бета'};
const tests={all:()=>true,release:v=>v[1]==='release',snapshot:v=>v[1]==='snapshot',fabric:v=>v[3],forge:v=>v[4],skins:v=>v[5],lan:v=>v[6].length};
let page=0,mode='all';const limit=6;
const esc=text=>String(text).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;');
function render(){
 const q=$('#query').value.toLowerCase().trim();
 const items=versions.filter(v=>tests[mode](v)&&(v[0].toLowerCase().includes(q)||v[2].startsWith(q)));
 if(q)items.sort((a,b)=>Number(b[0].toLowerCase()===q)-Number(a[0].toLowerCase()===q));
 const pages=Math.ceil(items.length/limit);
 page=Math.max(0,Math.min(pages-1,page));
 const start=page*limit;
 $('#rows').innerHTML=items.slice(start,start+limit).map(([v,type,date,fabric,forge,skins,lan])=>{
 const row=[forge?'Forge '+forge:'',fabric?'Fabric':''].filter(Boolean).join(' · ')||'Vanilla';
 return '<div class="vrow"><div class="ver"><strong>'+esc(v)+'</strong><small>'+labels[type]+'</small></div><time>'+date.split('-').reverse().join('.')+'</time><span>'+esc(row)+'</span>'+(skins?'<span class="yes">Ely.by</span>':'<span class="no">—</span>')+(lan.length?'<span class="yes room">'+esc(lan.join(' · '))+'</span>':'<span class="no">—</span>')+'</div>';
 }).join('')||'<div class="empty">Таких версий нет. <button class="text" id="reset">Сбросить фильтры</button></div>';
 if($('#reset'))$('#reset').onclick=()=>{$('#query').value='';$('[data-f="all"]').click()};
 $('#count').textContent=items.length?(start+1)+'–'+Math.min(start+limit,items.length)+' из '+items.length:'Нет совпадений';
 $('#current').textContent=pages?(page+1)+' / '+pages:'';
 $('#prev').disabled=!page;$('#next').disabled=page+1>=pages;
}
all('[data-f]').forEach(b=>b.onclick=()=>{mode=b.dataset.f;page=0;all('[data-f]').forEach(c=>c.setAttribute('aria-pressed',String(c===b)));render()});
$('#query').oninput=()=>{page=0;render()};
function turn(by){page+=by;render();if($('.directory').getBoundingClientRect().top<0)$('.directory').scrollIntoView()}
$('#prev').onclick=()=>turn(-1);$('#next').onclick=()=>turn(1);
render();
$('#copy').onclick=async()=>{
 const b=$('#copy');
 try{await navigator.clipboard.writeText($('#setupHash').textContent);b.textContent='Скопировано'}catch{
 const sel=getSelection(),range=document.createRange();range.selectNodeContents($('#setupHash'));sel.removeAllRanges();sel.addRange(range);b.textContent='Сумма выделена. Нажми Ctrl+C'
 }
 setTimeout(()=>b.textContent='Скопировать SHA-256',3200)
};
