import {$, api, actions, button, dialog, esc, field, date, pages} from "./ui.js";
import {local} from "./care.js";

const statuses={planned:"Запланирована",active:"Идёт",missed:"Пропущена",completed:"Завершена",cancelled:"Отменена",needs_review:"Требует проверки"};
const minutes=n=> (n>0?"+":"")+n+" мин";

export async function show(root,user) {
  const admin=user.role==="admin";
  const selected=admin?new URLSearchParams(location.search).get("user_id")||"":"";
  if(selected&&!/^\d+$/.test(selected))throw new Error("Проверьте номер волонтёра.");
  const who=admin&&!selected?"":admin?"users/"+selected:"me";
  const shifts=new Map();
  root.innerHTML=`<div class="line"><h1>Смены</h1>${admin?button("Назначить смену","new",true):""}</div>
   ${admin?`<form class="filters">${field("user_id","Номер волонтёра","text",selected,"inputmode=numeric pattern=[0-9]+")}
     <button class="button button-outline">Показать</button><a href="/shifts">Все смены</a><a href="/admin">Найти волонтёра</a></form>`:""}
   <div class="columns"><section id="schedule" class="stack"></section>
   ${who?'<aside class="card"><h2>Баланс времени</h2><strong id="balance">Загрузка…</strong><p class="muted">Минус нужно отработать. Плюс позволяет сократить следующую смену.</p><div id="history" class="stack"></div></aside>':""}</div>`;
  let balance;
  if(who) {
    try {
      balance=(await api(who+"/time-balance")).balance_minutes;
      $("#balance").textContent=minutes(balance);
      await pages(who+"/time-adjustments",$("#history"),entry=>`<p>Смена № ${entry.shift_id} · <strong>${minutes(entry.delta_minutes)}</strong><br>
       <small>${esc(statuses[entry.reason]||entry.reason)}</small></p>`);
    } catch {$("#balance").textContent="Баланс временно недоступен.";}
  }
  await pages("shifts"+(selected?"?user_id="+selected:""),$("#schedule"),shift=>{
    shifts.set(shift.id,shift);
    const {id,status}=shift;
    const pending=shift.balance_sync_status==="pending";
    const planned=status==="planned", active=status==="active";
    const start=new Date(shift.checked_in_at||shift.planned_start);
    const end=new Date(shift.planned_end);
    const recommended=new Date(start.getTime()+Math.max(0,shift.planned_minutes-balance)*60000);
    const future=planned&&start>Date.now();
    const editable=["completed","missed","needs_review"].includes(status);
    return `<article class="card"><div class="line"><h3>Смена № ${id} · Волонтёр № ${shift.user_id}</h3>
      <span class="pill">${statuses[status]}</span></div>
      <p>${date(shift.planned_start)} — ${date(shift.planned_end)}</p>
      <p class="muted">Норма ${shift.planned_minutes} мин · Отработано ${shift.worked_minutes} мин</p>
      ${shift.checked_in_at?`<p>Приход ${date(shift.checked_in_at)} · Уход ${date(shift.checked_out_at)}</p>`:""}
      ${(active||planned)&&balance!=null?`<p>С учётом текущего баланса можно уйти в ${date(recommended)}.</p>`:""}
      ${pending?'<p class="form-notice">Ожидаем синхронизации баланса. Обновите страницу через несколько секунд.</p>':""}
      ${shift.reason?`<p>Причина исправления — ${esc(shift.reason)}</p>`:""}
      <div class="actions">
      ${shift.user_id===user.id&&planned&&end>Date.now()?button("Отметить приход","in:"+id,true):""}
      ${shift.user_id===user.id&&active?button("Отметить уход","out:"+id,true):""}
      ${admin&&future?button("Перенести","plan:"+id)+button("Отменить","cancel:"+id):""}
      ${admin&&editable?button("Исправить отметки","correct:"+id):""}
      ${admin&&!selected?`<a href="/shifts?user_id=${shift.user_id}">Баланс волонтёра</a>`:""}
      </div></article>`;
  });
  const save=async(path,method,payload)=>{
    await api("shifts"+path,method,payload);
    location.reload();
  };
  const time=(key,label,value)=>field(key,label,"datetime-local",local(value),"required");
  const plan=id=>{
    const row=shifts.get(id)||{};
    dialog(id?"Перенос смены":"Назначение смены",
      (id?"":field("user_id","Номер волонтёра","text",selected,"inputmode=numeric pattern=[0-9]+ required"))+
      time("planned_start","Начало",row.planned_start)+time("planned_end","Окончание",row.planned_end),
      "Сохранить",data=>save(id?"/"+id:"",id?"PATCH":"POST",data));
  };
  actions(root,{
    new:()=>plan(),plan,
    in:id=>save("/"+id+"/check-in","POST"),
    out:id=>save("/"+id+"/check-out","POST"),
    cancel:id=>confirm("Отменить смену?")&&save("/"+id,"DELETE"),
    correct:id=>{
      const row=shifts.get(id);
      dialog("Исправление времени",time("checked_in_at","Приход",row.checked_in_at)+
        time("checked_out_at","Уход",row.checked_out_at)+field("reason","Причина исправления","text","","required"),
        "Пересчитать баланс",data=>save("/"+id,"PATCH",data));
    }
  });
}
