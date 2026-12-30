'use strict';
document.addEventListener('error',e=>{if(e.target.matches?.('.item img')){e.target.outerHTML='<i class="badge">'+I('cube')+'</i>'}},true);
const $=s=>document.querySelector(s), content=$('#content'), modal=$('#modal');
const secret=location.hash.slice(1);
const icons={
 library:'M4 3v18M9 3v18M14 4l5 16M2 21h20',
 friends:'M14 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0M2 20a8 7 0 0 1 16 0M17 4a4 4 0 0 1 0 8M18 14a6 6 0 0 1 4 6',
 home:'M3 10 12 3 21 10V20H15V14H9V20H3Z',
 discover:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
 profiles:'M2 7 12 2 22 7 12 12Z M2 12 12 17 22 12 M2 17 12 22 22 17',
 skins:'M8 3Q12 10 16 3L22 7 19 12 17 11V21H7V11L5 12 2 7Z',
 account:'M16 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21a8 7 0 0 1 16 0',
 folder:'M2 7V5Q2 4 4 4H9L12 7H20Q22 7 22 9V18Q22 20 20 20H4Q2 20 2 18ZM2 10H22',
 settings:'M9 5 10 2H14L15 5 18 6 21 6 22 10 20 12 22 15 20 18 17 18 15 20 14 22H10L9 19 6 18 3 18 2 14 4 12 2 9 4 6 7 6Z M15.5 12a3.5 3.5 0 1 1-7 0 3.5 3.5 0 1 1 7 0',
 down:'M6 9 12 15 18 9',right:'M9 5 16 12 9 19',arrow:'M4 12H20M14 6 20 12 14 18',out:'M5 19 19 5M6 5H19V18',
 play:'M6 4Q6 2 8 3L21 11Q22 12 21 13L8 21Q6 22 6 20Z',
 cube:'M12 2 21 7 21 17 12 22 3 17 3 7ZM3 7 12 12 21 7M12 12V22',
 plus:'M4 12H20M12 4V20',get:'M12 3V15M7 10 12 15 17 10M4 16V20H20V16',search:'M18 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0M16 16 22 22',
 check:'M4 12 10 18 21 5',refresh:'M21 10A9 9 0 1 0 20 16M21 4V10H15'
};
const I=k=>'<i class="'+(k==='down'?'chev':'')+'"><svg viewBox="0 0 24 24" fill="'+(k==='play'?'currentColor':'none')+'" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="'+icons[k]+'"/></svg></i>';
const esc=s=>String(s??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const pages={home:'Главная',discover:'Каталог',profiles:'Мои профили',library:'Библиотека',skins:'Скины',friends:'Друзья',settings:'Настройки'};
const cats={mod:'Моды',resourcepack:'Ресурс-паки',shader:'Шейдеры',modpack:'Сборки'};
const colors=['#53358977','#286d5c77','#894a2e77','#31599277'];
const art=[
 ['#492485','#9252ed','#c088ff','#f4e3ff',['0000000110000000','0000001331000000','0000001341000000','0001111341111000','0013333333332100','0013443333222100','0013432111222100','0113331441222110','1333321441222221','1223321111222221','0113222222222110','0012222222222100','0012222222221100','0001111221111000','0000001221000000','0000000110000000']],
 ['#28503c','#559646','#86eb67','#d4ff98',['0000000330000000','0000033443300000','0003344333433000','0333433333333330','3333334333433333','2233333333333322','2322333333332221','2223223333222121','2222222332211111','1221222221111121','0112221221111210','0011222211111100','0000112211110000','0000001211000000','0000000110000000']],
 ['#bc592a','#ff933d','#ffcb59','#fff4ba',['0000000220000000','0000000330000000','0022000000002200','0023003333003200','0000034444300000','0000344444430000','0003444444443000','2303444444443032','2303334444433032','0003333333333000','0000233333320000','0000023333200000','0023002222003200','0022000000002200','0000000330000000','0000000220000000']],
 ['#273d93','#3977d4','#6dbbff','#c4f5ff',['0000000440000000','0000044334400000','0004433333344000','0443333333333440','0334333333334330','0233443333443220','0022334444332200','0433223333223340','0333322222233320','0022333333332100','0433223333223340','0333322222233320','0223333333333220','0002223333222000','0000022222200000','0000000110000000']]
];
function pixel(n){
 const a=art[n];let paths='';
 a[4].forEach((line,y)=>[...line].forEach((c,x)=>{if(+c)paths+='<path fill="'+a[c-1]+'" d="M'+x+' '+y+'h1v1h-1z"/>'}));
 return '<svg class="art" shape-rendering="crispEdges" viewBox="0 0 16 16">'+paths+'</svg>';
}
$('#menu').innerHTML=Object.keys(pages).slice(0,6).map(k=>'<button class="nav" data-page="'+k+'" title="'+pages[k]+'">'+I(k)+'<span>'+pages[k]+'</span></button>').join('');
$('#folder').innerHTML=I('folder')+'<span>Папка игры</span>';$('#folder').title='Папка игры';
$('#settings').innerHTML=I('settings')+'<span>Настройки</span>';$('#settings').title='Настройки';
let state,p,page='home',kind='mod',query='',offset=0,stamp=0,waiting=false,timer,confirmAction,skinURL='',nick='';
async function api(action,params={}){
 let response=await fetch('/api',{method:'POST',headers:{'Content-Type':'application/json','X-Vayo':secret},body:JSON.stringify({action,id:p?.ID,...params})});
 if(!response.ok)throw Error('Соединение с лаунчером прервано. Открой Vayolaunch заново.');
 const result=await response.json();if(result.error)throw Error(result.error);return result.data;
}
function toast(text,err=false,sticky=false){
 clearTimeout(timer);const t=$('#toast');t.hidden=false;t.className=err?'error':'';t.textContent=text;
 if(!sticky)timer=setTimeout(()=>t.hidden=true,err?8500:4900);
}
function apply(data){state=data;p=state.profiles.find(a=>a.ID===state.active)||state.profiles[0]}
async function sync(){apply(await api('state'))}
async function run(fn){
 if(waiting)return;waiting=true;
 try{await fn()}catch(e){toast(e.message,true)}finally{waiting=false}
}
function show(to=page){
 page=to;stamp++;window.scrollTo(0,0);
 $('#page').textContent=pages[page];
 document.querySelectorAll('.nav').forEach(el=>el.classList.toggle('active',el.dataset.page===page));
 $('#account').innerHTML=(page==='home'?'<button data-page="friends" class="buddy" title="Играть вместе">'+I('friends')+'<span>Друзья</span></button>':'')+'<button data-do="account"  title="Игровой ник и аккаунт"><span class="avatar">'+I('account')+'</span>'+esc(state.online||state.player||'Ввести ник')+I('down')+'</button>';
 ({home,discover,profiles,library,skins,friends,settings})[page]();
}
function home(){
 content.innerHTML=`<div class="hero"><div><div class="eyebrow">${I('cube')} JAVA EDITION</div><h2>Minecraft</h2>
 <div class="actions"><button data-do="play" class="primary play">${I('play')}Играть</button>
 <button class="pick" data-do="versions" title="Выбрать версию игры"><span><b>${esc(p.Loader)} · ${esc(p.MC)}</b><small>${esc(p.Name)}</small></span>${I('down')}</button></div></div></div>
 <div class="quick"><b>Версии</b>${['26.4.1','1.21.1','1.20.1','1.16.5','1.12.2','1.8.9'].map(mc=>`<button data-quick="${mc}" class="${mc===p.MC?'chosen':''}">${mc}</button>`).join('')}<button class="all" data-do="versions">Все ${state.count} ${I('arrow')}</button></div>
 <div class="between head"><h2>Дополнения</h2><div class="row"><button class="text" data-page="library">Установленные</button><button class="text" data-page="discover">Весь каталог ${I('arrow')}</button></div></div>
 <div class="tiles">${Object.keys(cats).map((k,n)=>`<button data-cat="${k}" class="tile" style="--tint:${colors[n]}">${I('out')}${pixel(n)}<span>${cats[k]}<small>${n==3?'Новый профиль':'Установлено · '+(p.Counts[k]||0)}</small></span></button>`).join('')}</div>
 <div class="strip row"><i class="badge">${I('skins')}</i><div class="grow"><b>Скины Ely.by</b><small>${p.Ely?'Подключены для профиля «'+esc(p.Name)+'»':'Проверь свой скин и скин друга по нику'}</small></div><button class="text" data-page="skins">${p.Ely?'Открыть':'Настроить'} ${I('right')}</button></div>`;
}
let section='mod', localQuery='';
const localTitles={mod:'Моды',resourcepack:'Ресурс-паки',shader:'Шейдеры',world:'Миры',backup:'Копии'};
const isBestia=q=>/^(senorbestia|сеньорбестия|сеньорбестиа|мистербист|mrbeast)(100jar)?$/.test(q.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f\s._-]/g,''));
function profileTools(active=false){
 return `<div class="profileTools"><div class="grow"><b>${esc(p.Name)}</b><small>${esc(p.Loader)} · ${esc(p.MC)} · ${p.Memory} ГБ</small></div><button data-do="editProfile">${I('settings')}Настроить</button><button data-page="${active?'library':'profiles'}">${active?'Библиотека':'Сменить профиль'} ${I('right')}</button></div>`
}
function jarDialog(bestia){
 const help=bestia?'Понадобится senorbestia-1.0.0.jar от BloqueDeLava. Файл не входит в комплект. Создадим отдельный профиль Forge 1.20.1.':'Профиль «'+esc(p.Name)+'» · '+esc(p.Loader)+' '+esc(p.MC)+'. Проверь версию игры и зависимости вручную.';
 ask(bestia?'Señor Bestia · Forge 1.20.1':'Добавить мод из файла',`<p>${help}</p>
 <label>Файл мода<div class="row"><input class="grow" id="jarPath" placeholder="Путь к файлу .jar"><button data-do="browseJar">Обзор…</button></div></label>
 <p>Проверим копию через Microsoft Defender. Используй только файлы из надёжных источников. Проверка не гарантирует безопасность.</p>
 ${bestia?'<button data-do="bestiaLink" class="text">TeraBox автора · может потребоваться вход '+I('out')+'</button>':''}<small id="browseError" role="alert"></small>`,'Проверить и добавить',async()=>{
 toast('Проверка JAR…',false,true);
 apply(await api(bestia?'bestia':'localJar',{query:$('#jarPath').value}));
 section='mod';localQuery='';show('library');toast(bestia?'Профиль Señor Bestia создан':'Мод добавлен')
 });
}
function library(){
 const token=stamp,world=['world','backup'].includes(section);
 content.innerHTML=profileTools()+`<div class="tabs" id="localTabs"></div>
 <div class="search localSearch"><input type="search" aria-label="Поиск по файлам" id="localQuery" placeholder="Найти по названию" value="${esc(localQuery)}">
 <button data-do="refresh" title="Обновить список" aria-label="Обновить список">${I('refresh')}</button>
 ${world?'<button data-do="backups">'+I('folder')+'Папка копий</button>':(section==='mod'?'<button data-do="localJar">'+I('plus')+'Из JAR</button>':'')+'<button class="primary" data-cat="'+section+'">'+I('discover')+'Каталог</button>'}</div>
 <div id="localRows"><p>Читаю файлы…</p></div>`;
 api('library').then(files=>{
 if(token!==stamp)return;
 $('#localTabs').innerHTML=Object.entries(localTitles).map(([k,title])=>`<button data-section="${k}" class="${section===k?'chosen':''}">${title} <span>${files.filter(f=>f.Kind===k).length}</span></button>`).join('');
 const rows=files.filter(f=>f.Kind===section);
 function draw(){
 const visible=rows.filter(f=>f.Name.toLowerCase().includes(localQuery.toLowerCase().trim()));
 let summary=section==='world'?'Сделай копию перед установкой модов или сменой версии.':section==='backup'?'При восстановлении появится отдельная папка мира. Исходный мир сохранится.':'Включено · '+rows.filter(f=>!f.Off).length+' из '+rows.length+'   /   '+(rows.reduce((n,f)=>n+Math.max(f.Size,0),0)/1048576).toFixed(1)+' МБ в файлах';
 $('#localRows').innerHTML='<p class="hint">'+summary+'</p>'+(visible.length?'<div class="localTable">'+visible.map(f=>{
 const ext=world?'':f.Size<0?'Папка':f.Size<1048576?Math.ceil(f.Size/1024)+' КБ':(f.Size/1048576).toFixed(1)+' МБ';
 const op=world?(section==='world'?'backup':'restore'):'toggle';
 const title=world?(section==='world'?'Сделать копию':'Восстановить'):f.Off?'Включить':'Отключить';
 return `<div class="localItem ${f.Off?'inactive':''}"><i class="badge">${I(world?'folder':'cube')}</i><div class="grow"><b>${esc(f.Name)}</b><small>${ext?ext+' · ':''}${esc(f.Date)}</small></div>
 ${world?'':'<span class="localStatus">'+(f.Off?'Отключено':'Включено')+'</span>'}
 <button data-do="${op}" data-name="${esc(f.Name)}" data-off="${f.Off}">${title}</button></div>`
 }).join('')+'</div>':`<div class="panel emptyLocal">${I('folder')}<h3>${localQuery?'Совпадений нет':'Здесь пока пусто'}</h3>
 ${localQuery?'<button data-do="clearLocal">Очистить поиск</button>':section==='world'?'<button data-do="importFolder">Импорт папки Minecraft</button>':world?'<button data-section="world">К мирам</button>':'<button data-cat="'+section+'">Выбрать в каталоге</button>'}</div>`);
 }
 $('#localQuery').oninput=e=>{localQuery=e.target.value;draw()};draw();
 }).catch(e=>{if(token===stamp)$('#localRows').textContent=e.message})
}

function discover(){
 content.innerHTML=`<div class="between"><span class="pill">${I('cube')} ${esc(p.Name)} · ${esc(p.Loader)} ${esc(p.MC)}</span><button class="text" data-page="profiles">Сменить профиль ${I('right')}</button></div>
 <div class="tabs">${Object.keys(cats).map(k=>`<button data-cat="${k}" class="${kind==k?'chosen':''}">${cats[k]}</button>`).join('')}</div>
 <form class="search" id="find"><input id="q" maxlength="80" placeholder="Поиск на Modrinth" value="${esc(query)}"><button class="primary">${I('search')}Найти</button></form>
 <small>${({mod:'Обязательные зависимости из Modrinth установятся автоматически.',resourcepack:'После установки включи набор ресурсов в настройках игры.',shader:'Установим '+(p.Loader==='Forge'?'Oculus, если он доступен для версии':'Iris')+' с зависимостями. Выбери шейдер в настройках графики.',modpack:'Поддерживаются сборки Forge, Fabric и Vanilla с файлами Modrinth. Для каждой создаётся отдельный профиль.'})[kind]}</small>
 <div id="externalResult"></div>
 <div id="results" class="results"><p>Загружаю каталог…</p></div>`;
 $('#find').onsubmit=e=>{e.preventDefault();query=$('#q').value.trim();offset=0;show()};
 if(kind==='mod'&&isBestia(query)){
 $('#externalResult').innerHTML=`<div class="strip row"><i class="badge">${I('cube')}</i><div class="grow"><b>Señor Bestia</b><small>Отдельный профиль Forge 1.20.1 · нужен локальный файл JAR</small><small>Текущий профиль останется без изменений.</small></div><button class="primary" data-do="bestia">Выбрать JAR</button></div>`;
 $('#results').innerHTML='';return
 }
 const id=stamp;
 api('search',{mc:p.MC,loader:p.Loader,kind,query,offset}).then(data=>{
 if(id!==stamp)return;
 $('#results').innerHTML=(data.hits||[]).map(h=>`<div class="item">${h.icon_url?'<img loading="lazy" src="'+esc(h.icon_url)+'" alt="">':''}
 <div class="grow"><h3>${esc(h.Title)}</h3><small>${esc(h.Author)} · ${h.Downloads.toLocaleString('ru-RU')} загрузок</small><p>${esc(h.Description)}</p></div>
 <button title="Установить" data-install="${esc(h.project_id)}" data-title="${esc(h.Title)}">${I('get')}Установить</button></div>`).join('')||'<div class="panel"><p>Нет результатов для '+esc(p.Loader)+' '+esc(p.MC)+'. Попробуй другую версию или название.</p><div class="row"><button data-do="versions">Выбрать версию</button>'+(kind==='mod'?'<button data-do="localJar">Добавить из JAR</button>':'')+'</div></div>';
 $('#results').innerHTML+=`<div class="between"><button data-do="prev" ${offset?'':'disabled'}>Назад</button><small>Страница ${offset/12+1}</small><button data-do="next" ${offset+12<data.total_hits?'':'disabled'}>Далее</button></div>`;
 }).catch(e=>{if(id===stamp)$('#results').innerHTML='<p>'+esc(e.message)+'</p><button data-do="retry">Повторить</button>'});
}
const types={release:'Релизы',snapshot:'Снапшоты',old_beta:'Бета',old_alpha:'Альфа'};
const shortType={release:'Релиз',snapshot:'Снапшот',old_snapshot:'Ранний снапшот',old_beta:'Бета',old_alpha:'Альфа',experiment:'Эксперимент'};
let editions=null;
async function picker(separate=false,source=null){
 editions??=await api('versions');
 let chosen=editions[0];
 modal.classList.add('picker');
 modal.addEventListener('close',()=>modal.classList.remove('picker'),{once:true});
 ask('Версия Minecraft',`
 <div class="filter"><input type="search" autofocus id="vquery" placeholder="Поиск по версии или году" aria-label="Поиск версии"><select id="group" aria-label="Тип версии"><option value="">Все версии · ${editions.length}</option><option value="skins">С Ely.by</option><option value="fabric">С Fabric</option><option value="forge">С Forge</option>${Object.keys(types).map(t=>'<option value="'+t+'">'+types[t]+'</option>').join('')}</select></div>
 <div class="vlist" id="versions"></div>
 <div class="between"><small id="found"></small><small id="selection"></small></div>
 <div class="filter"><label>${separate?'Название профиля':'Версия Minecraft'}<input id="name" maxlength="36" placeholder="Автоматически" ${separate?'':'readonly'}></label><label>Загрузчик<select id="loader"><option value="Fabric">Fabric</option><option value="Forge">Forge</option><option value="Vanilla">Vanilla</option></select></label></div>
 <label class="skincheck"><input type="checkbox" id="autocsl"><span id="compat"></span></label>`,
 source?'Скопировать в новый профиль':separate?'Создать профиль':'Выбрать версию',async()=>{
 if(source)toast('Копирование файлов…',false,true);
 apply(await api(source?'import':separate?'create':'choose',{...source,mc:chosen.Version,name:$('#name').value.trim(),loader:$('#loader').value,skins:$('#autocsl').checked}));show('home');toast('Выбрано · '+p.MC+' · '+p.Loader);
 });
 const group=$('#group'),field=$('#vquery'),box=$('#versions'),loader=$('#loader'),toggle=$('#autocsl');
 function availability(){
 const ok=chosen?.Skins&&loader.value!=='Vanilla';
 toggle.checked=!!ok&&!source;toggle.disabled=!ok;
 $('#compat').textContent=ok?'Подключить Ely.by из комплекта':chosen?.Skins?'Для скинов Ely.by выбери Fabric или Forge':'Для этой версии нет встроенной поддержки Ely.by';
 $('#name').placeholder=chosen?loader.value+' '+chosen.Version:'Автоматически';
 }
 function choose(v,scroll=false){
 chosen=v;
 $('#selection').textContent=v?'Выбрано · '+v.Version:'';
 $('#modal [data-do="ok"]').disabled=!v;
 const forge=state.forge[v?.Version];
 loader.options[1].disabled=!forge;loader.options[1].textContent=forge?'Forge '+forge.Build:'Forge';
 loader.value=forge&&(group.value==='forge'||(!group.value&&loader.value==='Forge'))?'Forge':v?.Fabric?'Fabric':'Vanilla';loader.options[0].disabled=!v?.Fabric;
 availability();
 box.querySelector('.selected')?.classList.remove('selected');
 if(v){const line=Array.from(box.children).find(el=>el.dataset.mc===v.Version);if(line){line.classList.add('selected');if(scroll)line.scrollIntoView({block:'nearest'})}}
 }
 function render(first=false){
 const q=field.value.trim().toLowerCase(),t=group.value;
 const values=editions.filter(v=>(!t||v.Type===t||t==='skins'&&v.Skins||t==='fabric'&&v.Fabric||t==='forge'&&state.forge[v.Version])&&(v.Version.toLowerCase().includes(q)||v.Date.startsWith(q)));
 const exact=values.find(v=>v.Version.toLowerCase()===q);
 if(exact){values.splice(values.indexOf(exact),1);values.unshift(exact)}
 $('#found').textContent='Найдено · '+values.length;
 box.innerHTML=values.map(v=>`<button class="vrow" data-mc="${esc(v.Version)}"><b>${esc(v.Version)}</b><small>${esc(shortType[v.Type]||v.Type)}</small><span>${v.Skins?'Ely.by':v.Fabric?'Fabric':''}</span><small>${esc(v.Date.slice(0,6))}</small></button>`).join('')||'<p>Совпадений нет. Измени фильтр или запрос.</p>';
 box.scrollTop=0;choose(first&&values.includes(chosen)?chosen:values[0],true);
 }
 box.onclick=e=>{const el=e.target.closest('button');if(el)choose(editions.find(v=>v.Version===el.dataset.mc))};
 if(source){toggle.parentElement.hidden=true;toggle.parentElement.style.display='none';chosen=editions.find(v=>v.Version===p.MC)||chosen}
 loader.onchange=availability;group.onchange=()=>render();field.oninput=()=>render();render(true);field.focus();
}

function profiles(){
 content.innerHTML=`<div class="between"><button class="text" data-do="refresh">${I('refresh')}Обновить</button><button class="primary" data-do="new">${I('plus')}Создать профиль</button></div>
 <div class="activeTools">${profileTools(true)}</div>
 <div class="strip row"><div class="grow"><b>Из другого лаунчера</b><small>Скопировать миры и настройки в новый профиль</small></div><button data-do="importFolder">${I('folder')}Импорт папки</button></div>
 <div class="strip row"><div class="grow"><b>Señor Bestia</b><small>Forge 1.20.1 · Установка из своего JAR</small></div><button data-do="bestiaLink">Источник</button><button data-do="bestia">Установить</button></div>
 <div class="profiles">${state.profiles.map(a=>`<button class="profile ${p.ID===a.ID?'selected':''}" data-id="${esc(a.ID)}"><i class="badge">${I('cube')}</i><span class="grow"><b>${esc(a.Name)}</b><small>${esc(a.Loader)} · ${esc(a.MC)} &nbsp; / &nbsp; Модов · ${a.Counts.mod||0}</small></span>${a.Rooms?'<span class="pill">LAN+</span>':''}${a.Ely?'<span class="pill green">Ely.by</span>':''}${p.ID===a.ID?I('check'):'Выбрать'}</button>`).join('')}</div>
 <div class="strip row"><div class="grow"><b>Готовые сборки</b><small>Импортируй сборку с Modrinth в отдельный профиль.</small></div><button data-cat="modpack" class="text">К сборкам ${I('arrow')}</button></div>`;
}
function skins(){
 content.innerHTML=`<div class="skins"><div class="panel stage" id="stage"><img src="mark.svg" alt=""><p>Здесь появится скин</p></div><div>
 <div class="panel"><div class="between"><h2>Ely.by</h2><span class="pill ${p.Ely?'green':''}">${p.Ely?'Подключено':'Не подключено'}</span></div>
 <p>Зарегистрируйся с тем же ником, что в Minecraft, и выбери скин на сайте.</p>
 <div class="wrap"><button data-do="register">Регистрация на Ely.by ${I('out')}</button><button data-do="ely">Выбрать скин ${I('out')}</button></div>
 <p>Проверь свой скин или скин друга по игровому нику.</p>
 <form id="lookup" class="search"><input id="nick" placeholder="Ник в игре" value="${esc(nick||state.nick)}" maxlength="16" required><button>Проверить</button></form>
 <div class="between"><button class="text" data-do="remember">Запомнить мой ник</button></div></div>
 <div class="panel"><h3>Скины в игре · ${esc(p.Name)}</h3><p>Включи Ely.by на обоих компьютерах. У каждого игрока ник в Minecraft должен совпадать с его ником на Ely.by. Затем перезапустите игру.</p>
 <button data-do="enable" class="primary" ${p.Ely?'disabled':''}>${I(p.Ely?'check':'get')}${p.Ely?'Ely.by подключён':'Подключить Ely.by'}</button>
 <p><small>CustomSkinLoader для Fabric и Forge будет искать текстуры на Ely.by. Сервер или другой мод может менять скины. Для локальной игры укажи совпадающий ник на главной.</small></p></div></div></div>`;
 $('#lookup').onsubmit=e=>{e.preventDefault();run(async()=>{const n=$('#nick').value.trim();toast('Запрашиваю скин…',false,true);skinURL='';$('#stage').textContent='Загрузка…';try{skinURL=await api('skin',{nick:n});nick=n;await draw();$('#toast').hidden=true}catch(e){$('#stage').textContent='Скин не получен';throw e}})};
 if(!p.Ely&&p.Loader!=='Fabric'&&p.Loader!=='Forge'){$('[data-do="enable"]').textContent='Выбрать версию с Ely.by';$('[data-do="enable"]').dataset.do='withskins'}
 if(skinURL)draw().catch(()=>{});
 else if(state.nick)setTimeout(()=>{if(page==='skins'&&!waiting)$('#lookup').requestSubmit()},50);
}
async function draw(){
 const img=new Image();img.src=skinURL;await img.decode();
 if(page!=='skins')return;
 $('#stage').innerHTML='<canvas width="16" height="32"></canvas><b>'+esc(nick)+'</b><small>Предпросмотр Ely.by</small>';
 const ctx=$('canvas').getContext('2d');ctx.imageSmoothingEnabled=false;
 const blit=(x,y,w,h,a,b)=>ctx.drawImage(img,x,y,w,h,a,b,w,h);
 blit(8,8,8,8,4,0);blit(40,8,8,8,4,0);blit(20,20,8,12,4,8);blit(44,20,4,12,0,8);blit(4,20,4,12,4,20);
 if(img.height===64){blit(36,52,4,12,12,8);blit(20,52,4,12,8,20);blit(20,36,8,12,4,8);blit(44,36,4,12,0,8);blit(52,52,4,12,12,8);blit(4,36,4,12,4,20);blit(4,52,4,12,8,20)}
 else{ctx.translate(16,0);ctx.scale(-1,1);blit(44,20,4,12,0,8);blit(4,20,4,12,4,20)}
}
let hostGuide=true,friendQuery='';
function drawVisibility(){
 if(!$('#vis'))return;
 const mode=state.visibility;
 $('#vis').textContent=({visible:'Виден в поиске',connecting:'Подключение…',retry:'Нет связи · повторяем',off:'Скрыт от поиска'})[mode];
 $('#vis').className=mode;
 $('#toggleVis').textContent=!(state.online||state.player)?'Ввести ник':mode==='off'?'Стать видимым':'Скрыться';
}
function guide(){
 $('#how').innerHTML=`<div class="role"><button data-do="hostGuide" class="${hostGuide?'active':''}">Я открываю мир</button><button data-do="joinGuide" class="${hostGuide?'':'active'}">Я подключаюсь</button></div>
 <ol>${(hostGuide?[
 'В <b>LAN+ Friends → Add</b> добавь друга по нику. Дождись, пока он примет заявку.',
 'Открой <b>Host a World</b> и выбери свой мир. Для локальных ников включи <b>Allow non-premium</b>. В этом режиме ники не проверяются.',
 'Выбери <b>Invite only</b>, отметь друга и нажми <b>Host now</b>. Оставайся в игре.'
 ]:[
 'Выбери ту же версию, загрузчик и моды, что и у друга. Запусти игру с <b>LAN+</b>.',
 'Открой <b>LAN+ Friends → Requests</b> и прими заявку друга. Попроси его пригласить тебя в мир.',
 'Нажми <b>Accept</b> в приглашении. Если друг прислал код, введи его в <b>Join → Invite code</b>. Для закрытого мира ты должен быть в списке приглашённых.'
 ]).map(step=>'<li>'+step+'</li>').join('')}</ol>`;
}
function friends(){
 const current=p.MC+' '+p.Loader,compatible=Object.hasOwn(state.rooms,current);
 const user=state.online||state.player;
 content.innerHTML=`
 <div class="together">
 <div class="eyebrow">${I('friends')} LAN+ &nbsp; / &nbsp; КОМНАТЫ</div>
 <h2>Играйте вместе</h2>
 <p>${compatible?'Выберите одинаковую версию и моды на обоих компьютерах.':'Для комнаты выбери один из профилей ниже.'}</p>
 <div class="wrap pairs">${Object.keys(state.rooms).sort().map(key=>`<button data-pair="${key}" class="${key===current?'chosen':''}">${current===key?I('check'):''}${key}</button>`).join('')}</div>
 <div class="wrap launchrow">${compatible?`<button class="primary" data-do="startRoom" id="startRoom" ${gameActive?'disabled':''}>${I('play')}${p.Rooms?'Играть с LAN+':'Установить LAN+ и играть'}</button>`:''}<button class="change" data-page="profiles" title="Сменить профиль">${esc(p.Name)} ${I('right')}</button></div>
 </div>
 <div class="buddygrid">
 <div class="panel"><h2>Найти друга</h2>
 <div class="between myvis"><div class="row"><span class="avatar">${I('account')}</span><div><b>${esc(user||'Твой ник')}</b><small id="vis"></small></div></div><button class="text" data-do="visibility" id="toggleVis"></button></div>
 <form id="lookupFriend" class="search"><input aria-label="Ник друга" placeholder="Ник друга в Minecraft" required maxlength="16" id="other" value="${esc(friendQuery)}" autocomplete="off"><button class="primary">${I('search')}Найти</button></form>
 <div id="friendResult" role="status"></div>
 <small>Другу нужно открыть Vayolaunch и нажать «Стать видимым». Для приглашений в LAN+ поиск не нужен.</small>
 <small class="privacy">Поиск через ntfy.sh использует хеш ника. Ник не подтверждает личность.</small></div>
 <div class="panel"><h2>Как войти в один мир</h2><div id="how"></div></div></div>`;
 guide();drawVisibility();
 $('#lookupFriend').onsubmit=e=>{
 e.preventDefault();
 run(async()=>{
  const nick=friendQuery=$('#other').value.trim(),result=$('#friendResult');
  result.textContent='Ищу игрока…';
  $('#other').disabled=true;
  try{
   const info=await api('findFriend',{nick});
   if(!info.found){result.textContent='Игрок не найден. Возможно, он не в сети или скрылся из поиска.';return}
   const key=info.mc+' '+info.loader;
   const match=Object.hasOwn(state.rooms,key);
   result.innerHTML=`<div class="row foundFriend">${I('check')}<b>${esc(nick)} в сети</b> · ${esc(key)}</div>`+(key===current&&match?'У вас совпадают версия и загрузчик. Сверьте моды.':match?`<button class="text" data-pair="${esc(key)}">Выбрать версию друга ${I('arrow')}</button>`:'Для комнаты договоритесь об одной из версий выше.');
  }catch(error){result.textContent=error.message}finally{$('#other').disabled=false}
 });
 };
}

function settings(){
 content.innerHTML=`<div class="panel"><h2>Память и имя профиля</h2>${profileTools()}</div><div class="panel"><h2>Хранение файлов</h2><p class="hint">${esc(state.path)}</p><div class="row"><button data-do="storage">${I('folder')}Открыть папку</button><button data-do="folder">Папка игры</button></div>
 <p>Чтобы сменить диск, закрой игру и Vayolaunch. Перенеси всю папку вместе с runtime и VayolaunchData.</p></div>
 <div class="panel"><h2>Запуск Minecraft</h2><p>Vayolaunch сам запускает Minecraft Java Edition. Java 8, 17, 21 и 25 уже в комплекте. Файлы игры и библиотеки загружаются при первом запуске каждой версии.</p>
 <button class="primary" data-do="account">${I('account')}Игровой профиль</button></div>
 <div class="panel"><h3>Версии Minecraft · ${state.count}</h3><p>Список доступен без интернета. Обновление проверит новые версии в каталогах Mojang и Fabric.</p><button data-do="updateList">${I('refresh')}Обновить список версий</button></div>
 <div class="panel"><h3>Vayolaunch · 0.5.0 Alpha</h3><small>Windows x64 · Vanilla, Fabric и Forge · Каталог Modrinth · Скины Ely.by через CustomSkinLoader. Независимый проект, не связан с Mojang или Microsoft.</small></div>`;
}
function ask(title,body,label,fn){
 modal.innerHTML='<h2>'+esc(title)+'</h2>'+body+'<div class="actions"><button data-do="cancel">Отмена</button><button class="primary" data-do="ok">'+esc(label)+'</button></div>';
 confirmAction=fn;modal.showModal();
}
let gameActive=false;
function account(launch=false){
 ask('Игровой профиль',`<label>Твой ник в Minecraft<input id="player" maxlength="16" autofocus placeholder="Ник на Ely.by" value="${esc(state.player||state.nick)}"></label>
 <p>Локальный профиль для одиночной игры. Для скина укажи свой ник с Ely.by.</p>
 ${state.online?`<small>Активный аккаунт Microsoft · ${esc(state.online)}. Сохранение ника переключит тебя на локальный профиль.</small><button data-do="signout">Выйти</button>`:state.ms?'<button data-do="signin">Войти через Microsoft</button>':'<small>В этой сборке вход Microsoft не настроен. Серверы с обязательной проверкой аккаунта недоступны.</small>'}`,launch?'Играть':'Сохранить ник',async()=>{
 const name=$('#player').value.trim();apply(await api('player',{nick:name}));nick=name;skinURL='';show(page==='friends'?'friends':'home');if(launch)await perform('play');
 });
 $('#player').onkeydown=e=>{if(e.key==='Enter')$('#modal [data-do=ok]').click()};
}
async function perform(action,params={}){
 toast(action==='play'?'Подготовка Minecraft '+p.MC+'…':'Подготовка…',false,true);
 const result=await api(action,params);await sync();
 if(action==='install'){
 if(params.kind==='modpack'){show('home');toast('Сборка установлена · '+p.Name);return}
 toast(result.length?'Установлено · '+result.join(', '):'Уже установлено');
 }else if(action==='enable'){show();toast('Ely.by подключён. Перезапусти игру.')}
 else if(action==='play'){gameActive=true;toast('Запущена Java · Minecraft '+p.MC)}
}
document.addEventListener('click',e=>{
 const el=e.target.closest('button');if(!el||waiting||!p||el.closest("form"))return;
 const d=el.dataset;run(async()=>{
 if(d.pair){
 if(!Object.hasOwn(state.rooms,d.pair)||d.pair===p.MC+' '+p.Loader)return;
 const [mc,loader]=d.pair.split(' ');
 const profiles=state.profiles.filter(it=>it.MC===mc&&it.Loader===loader);
 const existing=profiles.find(it=>it.Rooms)||profiles.find(it=>it.Ely)||profiles[0];
 apply(existing?await api('select',{id:existing.ID}):await api('choose',{mc,loader,skins:true}));show('friends');return
 }
 if(d.quick){
 editions??=await api('versions');const v=editions.find(it=>it.Version===d.quick);
 if(!v) return picker();
 apply(await api('choose',{mc:v.Version,loader:v.Fabric?'Fabric':'Vanilla',skins:v.Skins}));show('home');return;
 }
 if(d.section){section=d.section;localQuery='';return show('library')}
 if(d.page){if(d.page==='library'){section='mod';localQuery='';await sync()}if(d.page==='profiles'||d.page==='friends')await sync();return show(d.page)}
 if(d.cat){kind=d.cat;query='';offset=0;return show('discover')}
 if(d.id){apply(await api('select',{id:d.id}));return show('home')}
 if(d.install)return ask(d.title,'<p>'+(kind==='modpack'?'Сборка установится в отдельный профиль Vayolaunch.':'Профиль «'+esc(p.Name)+'» · '+esc(p.MC)+'. Загрузим файлы с Modrinth вместе с обязательными зависимостями.')+'</p><small>Устанавливай дополнения только от авторов, которым доверяешь. Перед установкой закрой игру.</small>','Установить',()=>perform('install',{name:d.install,kind}));
 switch(d.do){
 case 'cancel':modal.close();break;
 case 'ok':modal.close();await confirmAction();break;
 case 'prev':offset-=12;show();break;
 case 'next':offset+=12;show();break;
 case 'retry':show();break;
 case 'refresh':await sync();show();break;
 case 'remember':apply(await api('nick',{nick:$('#nick').value.trim()}));toast('Ник сохранён для предпросмотра');setTimeout(()=>{if(page==='skins')$('#lookup').requestSubmit()},50);break;
 case 'importFolder':
 ask('Импорт папки Minecraft',`<p>Закрой игру в другом лаунчере. Выбери папку с saves или её родительскую папку с .minecraft.</p>
 <div class="row"><input class="grow" id="sourcePath" placeholder="Путь к папке .minecraft" autofocus><button data-do="browseGame">Обзор…</button></div>
 <p>Скопируем миры, настройки игры, список серверов, скриншоты, ресурс-паки и шейдеры. Оригиналы останутся на месте.</p>
 <label class="skincheck"><input type="checkbox" id="copyMods">Моды JAR и их настройки</label>
 <small>Копируй только проверенные моды. На следующем шаге укажи ту же версию игры и загрузчик, что в старом лаунчере.</small>`,'Выбрать версию',()=>picker(true,{query:$('#sourcePath').value,mods:$('#copyMods').checked}));break;
 case 'browseGame':{const path=await api('browseGame');if(path)$('#sourcePath').value=path;break}
 case 'bestiaLink':await api('bestiaLink');break;
 case 'editProfile':
 ask('Настройки профиля',`<label>Название<input id="profileTitle" maxlength="36" value="${esc(p.Name)}"></label><label>Лимит памяти Java<select id="ram">${Array.from({length:16},(_,i)=>'<option value="'+(i+1)+'" '+(p.Memory===i+1?'selected':'')+'>'+(i+1)+' ГБ</option>').join('')}</select></label><p>Оставь достаточно памяти для Windows и других программ. По умолчанию игре доступно 3 ГБ.</p>`,'Сохранить',async()=>{apply(await api('editProfile',{memory:Number($('#ram').value),name:$('#profileTitle').value}));show();toast('Настройки сохранены')});break;
 case 'toggle':{
 const off=d.off==='true',change=async()=>{apply(await api('toggle',{kind:section,name:d.name,off}));show();toast(off?'Дополнение включено':'Дополнение отключено')};
 if(!off&&section==='mod')return ask('Отключить мод?','<p>'+esc(d.name)+'</p><small>Без него могут перестать работать другие моды. Перед запуском сделай копию мира. Мод можно включить снова.</small>','Отключить',change);
 return change()}
 case 'backup':case 'restore':{
 const restore=d.do==='restore';
 return ask(restore?'Восстановить копию?':'Создать копию мира?', '<p>'+esc(d.name)+'</p><small>'+(restore?'Создадим отдельную папку в saves. Название мира в Minecraft может совпадать с оригиналом.':'Скопируем все файлы мира в папку backups профиля. Убедись, что на диске достаточно места.')+'</small>',restore?'Восстановить':'Создать копию',async()=>{toast('Копирую мир…',false,true);const name=await api(d.do,{name:d.name});section=restore?'world':'backup';localQuery='';show('library');toast('Готово · '+name)})}
 case 'clearLocal':localQuery='';show();break;
 case 'backups':return api('backups');
 case 'browseJar':try{const file=await api('browseJar');if(file)$('#jarPath').value=file}catch(e){$('#browseError').textContent=e.message}break;
 case 'localJar':return jarDialog(false);
 case 'bestia':return jarDialog(true);
 case 'new':return picker(true);
 case 'versions':return picker();
 case 'withskins':await picker();$('#group').value='skins';$('#group').onchange();break;
 case 'updateList':toast('Обновляю список…',false,true);editions=await api('updateList');await sync();show();toast('Доступно версий · '+editions.length);break;
 case 'enable':editions??=await api('versions');if(!editions.find(v=>v.Version===p.MC)?.Skins)return ask('Выбрать версию с Ely.by?', '<p>Для текущей версии встроенный мод не заявлен. В новом профиле можно выбрать совместимую версию.</p>','К версиям',async()=>{await picker();$('#group').value='skins';$('#group').onchange()});ask('Подключить Ely.by?','<p>Используем CustomSkinLoader из комплекта и поставим Ely.by первым источником скинов. Если конфигурация уже есть, сохраним её копию.</p>','Подключить',()=>perform('enable'));break;
 case 'account':return account();
 case 'visibility':
 if(!(state.online||state.player))return account();
 if(state.visibility!=='off'){apply(await api('hide'));drawVisibility();return}
 return ask('Стать видимым?', '<p>Пока окно открыто, любой, кто знает ник, может увидеть твою версию игры и загрузчик. Поиск через ntfy.sh использует хеш ника. Сервис видит IP при подключении.</p><small>Ники не подтверждены. Передавай приглашение только знакомому человеку в личной переписке.</small>', 'Стать видимым',async()=>{apply(await api('visible'));drawVisibility()});
 case 'startRoom':
 if(!(state.online||state.player))return account();
 if(p.Rooms)return perform('play');
 return ask('Установить LAN+ и играть?', '<p>Добавим мод из Modrinth в профиль «'+esc(p.Name)+'» вместе с обязательными зависимостями. Игра запустится автоматически.</p><small>Для комнат и приглашений мод обращается к backend.lanplus.dev. Перед открытием мира сделай резервную копию. Доверяй только знакомым игрокам.</small>', 'Установить и играть',async()=>{
 toast('Устанавливаю LAN+…',false,true);apply(await api('rooms'));show('friends');await perform('play');
 });
 case 'hostGuide':hostGuide=true;guide();break;
 case 'joinGuide':hostGuide=false;guide();break;
 case 'signin':case 'signout':modal.close();toast('Обновляю профиль…',false,true);await api(d.do);await sync();show();toast(state.online?'Вход выполнен · '+state.online:'Выход выполнен');break;
 case 'play':if(!state.player&&!state.online)return account(true);return perform('play');
 case 'storage':case 'folder':case 'register':case 'ely':await api(d.do);break;
 }
 });
});
setInterval(async()=>{try{const info=await api('ping');if(state){state.visibility=info.visibility;drawVisibility()}if(info.message&&waiting)toast(info.message,false,true);if(gameActive&&!info.run&&info.status&&!waiting)toast(info.status,info.status.includes('ошиб'));gameActive=info.run;if($('#startRoom'))$('#startRoom').disabled=gameActive;if($('.play')){$('.play').disabled=gameActive;$('.play').innerHTML=I('play')+(gameActive?'В игре':'Играть')}}catch{}},2200);
sync().then(()=>show()).catch(e=>toast(e.message,true));

window.addEventListener('pagehide',()=>{fetch('/api',{method:'POST',headers:{'X-Vayo':secret},body:JSON.stringify({action:'close'}),keepalive:true}).catch(()=>{})});
