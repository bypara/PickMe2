import {$, api, date, pages, actions, button, esc} from "./ui.js";

export async function show(root,user) {
  root.innerHTML=`<h1>Управление</h1><div class="columns"><section class="stack"><h2>Пользователи</h2>
    <div id="people" class="stack"></div></section><section class="stack"><h2>Доставка писем</h2>
    <div id="mail" class="stack"></div></section></div>`;
  await pages("users",$("#people"),u=>`<article class="card">
   <h3>${esc(u.full_name)}</h3><span>${esc(u.email)}</span>
   <small>№ ${u.id} · ${u.role==="admin"?"Администратор":"Волонтёр"} · ${u.active?(u.email_verified_at?"Почта подтверждена":"Ожидает подтверждения"):"Заблокирован"}</small>
   <div class="actions">${u.id!==user.id&&u.active?
     button(u.role==="admin"?"Снять права":"Назначить администратором",(u.role==="admin"?"volunteer":"admin")+":"+u.id)+button("Заблокировать","block:"+u.id):""}
   <a href="/shifts?user_id=${u.id}">Смены и баланс</a></div></article>`);
  await pages("admin/email-messages",$("#mail"),m=>`<article class="card"><strong>${esc(m.template)}</strong>
   <p>${esc(m.status)} · попыток ${m.attempts}</p><small>${date(m.created_at)}</small>
   ${m.status==="failed"?button("Повторить отправку","retry:"+m.id):""}</article>`);
  const change=async (id,role)=>{
    if(!confirm("Подтвердить изменение для пользователя № "+id+"?"))return;
    if(role) await api("users/"+id,"PATCH",{role});
    else await api("users/"+id,"DELETE");
    location.reload();
  };
  actions(root,{
   admin:id=>change(id,"admin"),volunteer:id=>change(id,"volunteer"),block:id=>change(id),
   retry:async id=>{await api("admin/email-messages/"+id+"/retry","POST");location.reload();}
  });
}
