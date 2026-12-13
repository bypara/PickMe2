import {$, api, brand, esc, button, errorBox} from "./ui.js";
import {auth} from "./auth.js";

const path = location.pathname.slice(1);
const root = $("#view");

async function start() {
  if (["login","register","email-verification","password-reset"].includes(path)) return auth(path);
  const user = await api("me").catch(e => {if (e.status!==401) throw e; return null;});
  $(".site-header").innerHTML=`<div>${user?`<a href="/profile" class="viewer">
   <span class="viewer-avatar">${esc(user.full_name.slice(0,1))}</span><div class="viewer-details"><strong>${esc(user.full_name)}</strong>
   <span>${user.role==="admin"?"Администратор":"Волонтёр"}</span></div></a>`:""}</div>
   ${brand}<div class="site-actions">${user?button("Выйти","logout"):'<a href="/login" class="button button-primary">Войти</a>'}</div>`;
  if (user) {
    $("[data-action=logout]").onclick=async () => {
      try { await api("logout","POST"); location.assign("/"); } catch (e) { errorBox(e); }
    };
    const tabs={shifts:"Смены",meetings:"Встречи",...(user.role==="admin"?{admin:"Управление"}:{}),notifications:"Уведомления",profile:"Профиль","":"Каталог"};
    $(".tabs").innerHTML=Object.entries(tabs).map(([url,label])=>`<a href="/${url}" ${url===path?'aria-current="page"':""}>${label}</a>`).join("");
  }
  if(user && path==="") api("me/attendance-notices?limit=1").then(({items})=>{
    if(!items.length)return;
    const banner=document.createElement("p");
    banner.className="form-notice";
    banner.innerHTML='<a href="/shifts">Проверьте отметки и баланс</a> — есть пропуски или недоработка.';
    root.before(banner);
  }).catch(()=>{});
  if(user) api("me/notifications/unread-count").then(({count})=>{
    if(count) $('a[href="/notifications"]').textContent+=" ("+count+")";
  }).catch(()=>{});
  if(path==="profile"){if(!user)return location.assign("/login");return (await import("./profile.js")).show(root,user);}
  if(path==="notifications"){if(!user)return location.assign("/login");return (await import("./notifications.js")).show(root,user);}
  if(path==="admin"){if(!user)return location.assign("/login");return (await import("./admin.js")).show(root,user);}
  return (await import("./animals.js")).show(root,user,path);
}

start().catch(e=>{root.textContent="";errorBox(e);});
