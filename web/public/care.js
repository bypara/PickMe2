import {$, api, actions, button, dialog, esc, field, date, pages} from "./ui.js";

export function local(iso) {
  if(!iso) return "";
  const d=new Date(iso);
  return new Date(d.getTime()-d.getTimezoneOffset()*60000).toISOString().slice(0,16);
}

export async function care(root,user,pet) {
  const box=document.createElement("section");
  box.className="card";
  root.prepend(box);
  if(!pet.care_tasks){box.textContent="Чек-лист временно недоступен.";return;}
  const path="animals/"+pet.id+"/care-tasks";
  box.innerHTML=`<div class="line"><h2>Уход</h2>${button("Добавить задачу","edit",true)}</div>
   <div class="actions">${button("Все","filter:all")}${button("К выполнению","filter:false")}${button("Готово","filter:true")}</div>
   <div class="stack" id="tasks"></div>`;
  const tasks=$("#tasks",box);
  const own=id=>id===user.id||user.role==="admin";
  const render=t=>`<article class="card"><div class="line"><h3>${esc(t.title)}</h3>
   <small>${t.completed_at?"Готово · "+date(t.completed_at)+" · № "+t.completed_by:t.due_at?"До "+date(t.due_at):"Без срока"}</small></div>
   <p>${esc(t.description)}</p><div class="actions">
   ${!t.completed_at?button("Выполнено","done:"+t.id,true):own(t.completed_by)?button("Открыть снова","undo:"+t.id):""}
   ${button("Изменить","edit:"+t.id)}${own(t.created_by)?button("Убрать","remove:"+t.id):""}</div></article>`;
  const load=filter=>pages(path+(filter!=="all"?"?completed="+filter:""),tasks,render);
  if(pet.care_tasks.next_cursor)await load("all");
  else tasks.innerHTML=pet.care_tasks.items.map(render).join("")||"Задач пока нет.";
  const change=async (key,method,values)=>{await api(key,method,values);await load("all");};
  actions(box,{
    filter:load,
    done:id=>change("care-tasks/"+id+"/completion","PUT"),
    undo:id=>change("care-tasks/"+id+"/completion","DELETE"),
    remove:id=>confirm("Скрыть задачу?")&&change("care-tasks/"+id,"DELETE"),
    edit:async id=>{
      const t=id?await api("care-tasks/"+id):{};
      dialog(id?"Изменить задачу":"Новая задача",
        field("title","Название","text",t.title,"required maxlength=200")+
        field("description","Описание","text",t.description)+field("due_at","Срок","datetime-local",local(t.due_at)),
        "Сохранить",data=>change(id?"care-tasks/"+id:path,id?"PATCH":"POST",data));
    }
  });
}
