import {$, esc, api, pages, field, select, dialog, button, actions, errorBox} from "./ui.js";

const statuses={available:"Ищет дом",treatment:"На лечении",adopted:"Дома"};
const photoURL=id=>"/api/animals/"+id+"/photo";
function media(a,detail=false) {
  return `<div class="animal-media ${detail?"animal-detail-media":""}">
    <div class="animal-placeholder"><span class="brand-mark"></span>Пока без фото</div>
    <img class="animal-photo" alt="${esc(a.name)}" src="${photoURL(a.id)}" loading="lazy">
    ${detail?"":`<dl class="animal-preview"><div><dt>Порода</dt><dd>${esc(a.breed)}</dd></div>
      <div><dt>Найден</dt><dd>${esc(a.found_location)}</dd></div></dl>`}</div>`;
}

function edit(a={}) {
  const panel=dialog(a.id?"Изменить карточку":"Добавить питомца",
    field("name","Кличка","text",a.name,"required maxlength=100")+
    field("breed","Порода","text",a.breed,"required maxlength=100")+
    field("found_location","Где нашли","text",a.found_location,"required maxlength=255")+
    (a.id?select("status","Статус",statuses,a.status):"")+
    field("photo","Фото JPEG или PNG до 5 МиБ","file","","accept=image/jpeg,image/png"),"Сохранить",
    async ({photo,...values})=>{
      const entry=await api(a.id?"animals/"+a.id:"animals",a.id?"PATCH":"POST",values);
      if(photo.size){
        const body=new FormData();
        body.set("photo",photo);
        const path="animals/"+entry.id+"/photo";
        try {
          try {await api(path,"POST",body);}
          catch(err){ if (err.status!==409) throw err; await api(path,"PUT",body); }
        } catch {sessionStorage.setItem("uploadWarning","Карточка сохранена. Проверьте формат и размер фото и повторите загрузку.");}
      }
      location.assign("/animals/"+entry.id);
    });
  if(!a.id)panel.classList.add("drawer");
}

export async function show(root,user,path) {
  root.addEventListener("error",event=>{
    if(event.target.matches("img.animal-photo"))event.target.hidden=true;
  },true);
  const id=path.match(/^animals\/(\d+)$/)?.[1];
  if(id)return detail(root,user,id);
  const params=new URLSearchParams(location.search);
  root.innerHTML=`<p class="catalog-eyebrow">С заботой о каждом</p>
    <div class="line"><h1>Животные</h1>${user?button("+ Добавить животное","add",true):""}</div>
    <p class="catalog-lead">Подопечные приюта, которым мы помогаем найти дом.</p>
    <form class="filters" action="/">${field("q","Поиск","search",params.get("q")||"",'placeholder="Кличка, порода или место"')}
    ${select("status","Статус",{"":"Все питомцы",...statuses},params.get("status"))}
    <button class="button button-primary">Найти</button><a class="button button-outline" href="/">Сбросить</a></form>
    <div class="animal-grid"></div>`;
  actions(root,{add:()=>edit()});
  if(path==="animals/new"){if(!user)return location.assign("/login");edit();}
  const query=new URLSearchParams({q:params.get("q")||"",status:params.get("status")||""});
  await pages("animals?"+query,$(".animal-grid"),a=>`<a class="animal-card" href="/animals/${a.id}">
    ${media(a)}<div class="animal-caption"><div><h2>${esc(a.name)}</h2><small>${statuses[a.status]}</small></div>
    <span class="animal-arrow">→</span></div></a>`);
}

async function detail(root,user,id){
  const a=await api("animals/"+id+(user?"/details":""));
  document.title=a.name+" — PickMe2";
  root.innerHTML=`<a class="catalog-back" href="/">← Каталог</a><section class="animal-detail">
   ${media(a,true)}<div class="animal-detail-content"><h1>${esc(a.name)}</h1>
   <span class="pill">${statuses[a.status]}</span><dl><div><dt>Порода</dt><dd>${esc(a.breed)}</dd></div>
   <div><dt>Место обнаружения</dt><dd>${esc(a.found_location)}</dd></div>
   <div><dt>Медкнижка</dt><dd>${a.has_medical_book==null?"Сведения недоступны":a.has_medical_book?"Есть":"Пока не заполнена"}</dd></div></dl>
   <div class="actions">${user?(a.status==="available"?button("Познакомиться","meet",true):"")+button("Изменить","edit")+button("Удалить фото","removePhoto")+
    (user.role==="admin"?button("В архив","archive"):""):'<a href="/login">Войдите для записи на знакомство</a>'}</div>
   </div></section><div id="sections" class="stack"></div>`;
  if(user) (await import("./medical.js")).medical($("#sections"),user,a);
  if(user) await (await import("./care.js")).care($("#sections"),user,a);
  const warning=sessionStorage.getItem("uploadWarning");
  if(warning){sessionStorage.removeItem("uploadWarning");errorBox(new Error(warning));}
  actions(root,{
    meet:async()=> (await import("./meetings.js")).requestMeeting(id),
    edit:()=>edit(a),
    removePhoto:async()=>{if(confirm("Удалить фото?")){await api("animals/"+id+"/photo","DELETE");location.reload();}},
    archive:async()=>{if(confirm("Скрыть карточку из каталога?")){await api("animals/"+id,"DELETE");location.assign("/");}}
  });
}
