import {$, api, date, pages, actions, button, esc} from "./ui.js";

export async function show(root) {
  const box="me/notifications";
  const unread=new URLSearchParams(location.search).has("unread");
  root.innerHTML=`<h1>Уведомления</h1>
   <div class="stack"><div class="line"><a href="${unread?"/notifications":"/notifications?unread=1"}">${unread?"Показать все":"Только непрочитанные"}</a>
   ${button("Прочитать все","all")}</div><div class="stack" id="inbox"></div></div>`;
  let cutoff;
  await pages(box+(unread?"?unread=true":""),$("#inbox"),item=>{
    cutoff ||= item.created_at;
    return `<article class="card"><div class="line"><strong>${esc(item.title)}</strong><small>${date(item.created_at)}</small></div>
     <p>${esc(item.body)}</p><div class="actions">${item.read_at?"":button("Прочитано","read:"+item.id,true)}
     ${button("Скрыть","hide:"+item.id)}</div></article>`;
  });
  const update=async (id,method,data)=>{await api(box+"/"+id,method,data);location.reload();};
  actions(root,{
    all:()=>cutoff&&update("read-all","POST",{cutoff}),
    read:id=>update(id,"PATCH",{read:true}),hide:id=>update(id,"DELETE")
  });
  if(!cutoff) $('[data-action="all"]').disabled=true;
}
