import {$, api, actions, button, dialog, esc, field, form} from "./ui.js";
import {verification} from "./auth.js";

export function show(root,user) {
  root.innerHTML=`<h1>Профиль</h1><div class="columns">
    <article class="card"><h2>Личные данные</h2><form class="stack"></form></article>
    <article class="card"><h2>Доступ к аккаунту</h2><p>${esc(user.email)}</p>
    <div class="actions">${button("Сменить почту","email")}${button("Сменить пароль","password")}</div>
    <p class="muted">После изменения войдите заново на всех устройствах.</p></article></div>`;
  form($("form",root),field("full_name","Имя и фамилия","text",user.full_name,"required minlength=2 maxlength=100")+
    `<label><input type="checkbox" name="reminders" ${user.email_reminders?"checked":""}> Напоминания о встречах и сменах на почту</label>`,
    "Сохранить",async data=>{
      await api("users/"+user.id,"PATCH",{full_name:data.full_name,email_reminders:!!data.reminders});
      location.reload();
    });
  const change = email => {
    const path = email?"me/email-change":"me/password-change";
    dialog(email?"Смена почты":"Смена пароля",
      field("current_password","Текущий пароль","password","","required autocomplete=current-password")+
      (email?field("new_email","Новая почта","email","","required"):""),
      "Получить код",async values=>{
        const result=await api(path,"POST",values);
        const box=dialog("Подтверждение","","",()=>{});
        verification($("form",box),email?path+"/current":path,result.challenge_id,()=>location.assign("/login"));
      });
  };
  actions(root,{email:()=>change(true), password:()=>change(false)});
}
