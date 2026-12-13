import {$, api, brand, field, form, errorBox, button} from "./ui.js";

const password = (key,title) => field(key,title,"password","","required minlength=12 maxlength=128 autocomplete=new-password");
export function verification(root, action, id, finish) {
  const reset = ["password-reset","me/password-change"].includes(action);
  form(root,field("code","Шестизначный код из письма","text","","required pattern=[0-9]{6} maxlength=6 inputmode=numeric autocomplete=one-time-code") +
    (reset ? password("new_password","Новый пароль, от 12 символов") : ""),
    "Подтвердить", async values => {
      if (action==="me/email-change/current") {
        await api("me/email-change/confirm-current","POST",{...values,challenge_id:id});
        verification(root,"me/email-change",id,finish);
        return;
      }
      await api(action+"/confirm","POST",{...values,challenge_id:id});
      finish();
    });
  const hint = document.createElement("p");
  hint.className = "form-notice";
  hint.textContent = action==="me/email-change" ? "Введите код с нового адреса." :
    action==="me/email-change/current" ? "Введите код с текущего адреса." : "Проверьте почту. Код действует 10 минут.";
  root.prepend(hint);
  root.insertAdjacentHTML("beforeend",button("Запросить код повторно","resend"));
  const resend = $("[data-action=resend]",root);
  resend.onclick = async () => {
    resend.disabled = true;
    try {
      await api("auth-challenges/"+id+"/resend","POST");
      hint.textContent = "Новый код отправлен. Предыдущий больше не действует.";
      $("[role=alert]",root).hidden=true;
    } catch(err) {errorBox(err,root);}
    finally {resend.disabled=false;}
  };
}

export function auth(action) {
  const [title,lead] = {
    login:["С возвращением","Войдите, чтобы заботиться о подопечных."],
    register:["Стать волонтёром","Создайте аккаунт и подтвердите почту."],
    "password-reset":["Новый пароль","Укажите почту, с которой вы зарегистрировались."],
    "email-verification":["Подтвердить почту","Введите адрес своего аккаунта."]
  }[action];
  document.title=title+" — PickMe2";
  document.body.className="auth-body";
  document.body.innerHTML=`<main class="auth-layout">
    <aside class="auth-hero"><div class="auth-photo"><img src="/auth-hero.webp" alt="">${brand.replace('class="brand"','class="brand auth-brand"')}</div>
    <div class="auth-message"><p>Пусть у каждого<br>будет свой человек.</p><span>Приют для животных «PickMe2»</span></div></aside>
    <section class="auth-content"><div class="auth-panel"><p class="auth-eyebrow">Кабинет волонтёра</p>
    <h1>${title}</h1><p class="auth-lead">${lead}</p>
    <form class="auth-form"></form><p class="auth-switch">${action==="login"?
      '<a href="/register">Зарегистрироваться</a> <a href="/password-reset">Забыли пароль?</a><br><a href="/email-verification">Подтвердить почту</a>':'<a href="/login">Войти в аккаунт</a>'}</p>
    </div><p class="auth-footer">Вместе мы помогаем животным найти дом.</p></section></main>`;
  const root=$("form");
  const register=action==="register";
  form(root,(register ? field("full_name","Имя и фамилия","text","","required minlength=2 maxlength=100 autocomplete=name"):"")+
    field("email","Почта","email","","required autocomplete=username")+
    (register ? password("password","Пароль, от 12 символов")+password("repeat","Повторите пароль"):
    action==="login"?field("password","Пароль","password","","required autocomplete=current-password"):""),
    register?"Создать аккаунт":action==="login"?"Войти":"Получить код",async values=>{
      if (register && values.repeat!==values.password) throw new Error("Пароли не совпадают.");
      delete values.repeat;
      const result=await api(action,"POST",values);
      if(!result.challenge_id) {location.assign("/email-verification");return;}
      verification(root,register?"email-verification":action,result.challenge_id,()=>location.assign(action==="login"?"/":"/login"));
    });
}
