import {$, api, brand, esc, button, errorBox} from "./ui.js";
import {auth} from "./auth.js";

const path = location.pathname.slice(1);
const root = $("#view");

async function start() {
  if (["login","register","email-verification","password-reset"].includes(path)) return auth(path);
  const user = await api("me").catch(e => {
    if (e.status===401) return null;
    if (path!==""&&!/^animals\/[0-9]+$/.test(path)) throw e;
    errorBox(new Error("Не удалось проверить вход. Доступен публичный каталог."));
    return null;
  });
  $(".site-header").innerHTML=`<div>${user?`<a href="/profile" class="viewer">
   <span class="viewer-avatar">${esc(user.full_name.slice(0,1))}</span><div class="viewer-details"><strong>${esc(user.full_name)}</strong>
   <span>${user.role==="admin"?"Администратор":"Волонтёр"}</span></div></a>`:""}</div>
   ${brand}<div class="site-actions">${user?button("Выйти","logout"):'<a href="/login" class="button button-primary">Войти</a>'}</div>`;
  if (user) {
    $("[data-action=logout]").onclick=async () => {
      try { await api("logout","POST"); location.assign("/"); } catch (e) { errorBox(e); }
    };
    const tabs={"":"Каталог",meetings:"Встречи",shifts:"Смены",notifications:"Уведомления",profile:"Профиль"};
    if (user.role==="admin") tabs.admin="Управление";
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
  const screens={
    profile:()=>import("./profile.js"),
    meetings:()=>import("./meetings.js"),
    shifts:()=>import("./shifts.js"),
    notifications:()=>import("./notifications.js"),
    admin:()=>import("./admin.js")
  };
  if(Object.hasOwn(screens,path)){
    if(!user)return location.assign("/login");
    if(path==="admin"&&user.role!=="admin")throw new Error("Недостаточно прав.");
    return (await screens[path]()).show(root,user);
  }
  if(path===""||/^animals\/(new|[0-9]+)$/.test(path)){
    return (await import("./animals.js")).show(root,user,path);
  }
  root.innerHTML='<h1>Страница не найдена</h1><a href="/">В каталог</a>';
}

start().catch(e=>{root.textContent="";errorBox(e);});
