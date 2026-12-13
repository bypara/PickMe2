import {$, api, actions, button, dialog, esc, field, select, date, pages} from "./ui.js";
import {local} from "./care.js";

const states={pending:"На рассмотрении",approved:"Одобрена",rejected:"Отклонена",cancelled:"Отменена",completed:"Завершена"};

export function requestMeeting(petID,request={}) {
  dialog("Знакомство с питомцем",
    field("preferred_at","Удобное время","datetime-local",local(request.preferred_at),"required")+
    field("comment","Комментарий","text",request.comment),"Отправить",async values=>{
      await api(request.id?"meeting-requests/"+request.id:"animals/"+petID+"/meeting-requests",request.id?"PATCH":"POST",values);
      location.assign("/meetings");
    });
}

export async function show(root,user) {
  const admin=user.role==="admin";
  const status=new URLSearchParams(location.search).get("status")||"";
  root.innerHTML=`<h1>Заявки на знакомство</h1>
   <form class="filters">${select("status","Статус",{"":"Все заявки",...states},status)}
    <button class="button button-outline">Показать</button></form><section class="stack"></section>`;
  const items=new Map();
  await pages("meeting-requests?status="+encodeURIComponent(status),$("section",root),m=>{
    items.set(m.id,m);
    const open=m.status==="pending",approved=m.status==="approved";
    return `<article class="card">
     <div class="line"><h2><a href="/animals/${m.animal_id}">Питомец № ${m.animal_id}</a></h2>
      <span class="pill">${states[m.status]}</span></div>
     <p>Заявитель № ${m.user_id} · Удобное время ${date(m.preferred_at)}</p><p>${esc(m.comment)}</p>
     ${m.scheduled_at?`<strong>Встреча ${date(m.scheduled_at)}</strong>`:""}
     <div class="actions">
      ${open&&user.id===m.user_id?button("Изменить","edit:"+m.id):""}
      ${admin&&(open||approved)?button(open?"Согласовать":"Перенести","approve:"+m.id,true):""}
      ${admin&&open?button("Отклонить","reject:"+m.id):""}
      ${admin&&approved?button("Завершить","finish:"+m.id,true):""}
      ${open||approved?button("Отменить","cancel:"+m.id):""}</div></article>`;
  });
  const update=async(id,status,scheduled_at)=>{
    await api("meeting-requests/"+id,status?"PATCH":"DELETE",status?{status,scheduled_at}:undefined);
    location.reload();
  };
  actions(root,{
    edit:id=>requestMeeting(null,items.get(id)),
    cancel:id=>confirm("Отменить заявку?")&&update(id),
    finish:id=>update(id,"completed"),reject:id=>update(id,"rejected"),
    approve:id=>dialog("Время встречи",field("scheduled_at","Дата и время","datetime-local",
      local(items.get(id).scheduled_at||items.get(id).preferred_at),"required"),"Согласовать",v=>update(id,"approved",v.scheduled_at))
  });
}
