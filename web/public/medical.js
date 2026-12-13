import {$, api, actions, button, dialog, esc, field, select} from "./ui.js";

const types={vaccination:"Прививка",parasite_treatment:"Обработка от паразитов",note:"Заметка"};
const sexes={unknown:"Пол неизвестен",male:"Самец",female:"Самка"};
const owners={unknown:"Неизвестно",shelter:"Приют",private:"Частное лицо"};
const day=value=>value?value.split("-").reverse().join("."):"—";

export function medical(root,user,pet) {
  const box=document.createElement("section");
  box.className="card";
  root.append(box);
  const book=pet.medical_book;
  if(!book){box.textContent="Медкнижка временно недоступна.";return;}
  const profile=book.profile||{};
  const path="animals/"+pet.id+"/medical-book";
  const admin=user.role==="admin";
  const info=[
    ["Вид", profile.species],["Пол",sexes[profile.sex]],["Дата рождения",profile.birth_date&&day(profile.birth_date)],
    ["Окрас",profile.color],["Приметы",profile.distinguishing_marks],["Чип",profile.microchip_number],
    ["Владелец",profile.shelter_name||profile.owner_name||owners[profile.owner_status]],["Телефон",profile.owner_phone]
  ].filter(([,v])=>v).map(([label,v])=>`<p><small>${label}</small> ${esc(v)}</p>`);
  box.innerHTML=`<div class="line"><h2>Медкнижка</h2>${button(book.profile?"Изменить паспорт":"Заполнить паспорт","passport")}</div>
    <div>${info.join("")||"Паспорт пока не заполнен."}</div>
    <div class="line"><h3>История процедур</h3>${button("Добавить запись","record",true)}</div>
    ${book.records.map(row=>`<article class="card">
       <small>${day(row.occurred_on)} · ${types[row.record_type]}</small><h3>${esc(row.title)}</h3>
       ${row.product_name?esc(row.product_name):""}${row.notes?`<p>${esc(row.notes)}</p>`:""}
       ${row.next_due_on?`<p>Повторить ${day(row.next_due_on)}</p>`:""}
       ${admin?`<div class="actions">${button("Изменить","record:"+row.id)}${button("Скрыть","delete:"+row.id)}</div>`:""}
     </article>`).join("")||'<p class="muted">Записей пока нет.</p>'}`;
  actions(box,{
    passport:()=>{
      const f=(k,title,type="text",extra="")=>field(k,title,type,profile[k],extra);
      const panel=dialog("Паспорт питомца",f("species","Вид","text","required")+select("sex","Пол",sexes,profile.sex)+
        f("birth_date","Дата рождения","date")+f("color","Окрас")+f("distinguishing_marks","Особые приметы")+
        f("microchip_number","Номер чипа, 15 цифр","text","pattern=[0-9]{15} inputmode=numeric")+
        select("owner_status","Владелец",owners,profile.owner_status)+f("shelter_name","Название приюта")+
        f("owner_name","Имя владельца")+f("owner_phone","Телефон","tel"),"Сохранить",
        async values=>{await api(path+"/profile","PUT",values);location.reload();});
      const owner=$("select[name=owner_status]",panel);
      owner.onchange=()=>{
        for (const k of ["shelter_name","owner_name","owner_phone"]) {
          $(`[name=${k}]`,panel).closest("label").hidden=owner.value!==(k==="shelter_name"?"shelter":"private");
        }
      };
      owner.onchange();
    },
    record:id=>{
      const row=book.records.find(m=>m.id===id)||{};
      const panel=dialog(id?"Изменить запись":"Медицинская запись",
        select("record_type","Тип",types,row.record_type)+
        field("title","Название","text",row.title,"required maxlength=250")+
        field("occurred_on","Дата","date",row.occurred_on||new Date().toISOString().slice(0,10),"required")+
        field("product_name","Препарат","text",row.product_name)+field("next_due_on","Дата повторения","date",row.next_due_on)+
        field("notes","Комментарий","text",row.notes),"Сохранить",async values=>{
          await api(id?"medical-records/"+id:path+"/records",id?"PATCH":"POST",values);location.reload();
        });
      const type=$("select",panel);
      type.onchange=()=>{for(const name of ["product_name","next_due_on"])$(`[name=${name}]`,panel).closest("label").hidden=type.value==="note";};
      type.onchange();
    },
    delete:async id=>{if(confirm("Скрыть медицинскую запись?")){await api("medical-records/"+id,"DELETE");location.reload();}}
  });
}
