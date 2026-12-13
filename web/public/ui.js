export const $ = (selector, root = document) => root.querySelector(selector);
export const esc = value => String(value ?? "").replace(/[&<>"']/g, c =>
  ({"&":"&amp;", "<":"&lt;", ">":"&gt;", '"':"&quot;", "'":"&#39;"}[c]));
export const brand = '<a class="brand" href="/"><span class="brand-mark"></span>PickMe2</a>';
export const date = value => value ? new Date(value).toLocaleString("ru-RU", {
  dateStyle:"short", timeStyle:"short"
}) : "—";

const names = {code:"Код", password:"Пароль", new_password:"Новый пароль", current_password:"Текущий пароль",
  full_name:"Имя", email:"Почта", new_email:"Новая почта", microchip_number:"Номер чипа", next_due_on:"Следующая дата",
  planned_end:"Окончание смены", preferred_at:"Время встречи", photo:"Фото", occurred_on:"Дата записи"};

export async function api(path, method = "GET", data) {
  const options = {method};
  if (data instanceof FormData) options.body = data;
  else if (data !== undefined) {
    options.headers = {"Content-Type":"application/json"};
    options.body = JSON.stringify(data);
  }
  const response = await fetch("/api/" + path, options);
  if (response.status === 204) return {};
  const result = await response.json().catch(() => null);
  if (response.ok && result) return result;
  const fault = result?.error;
  const fields = Object.keys(fault?.fields || {}).map(k => names[k] || k);
  const error = new Error([fault?.message || "Сервис недоступен. Повторите позже.", ...fields].join(" "));
  error.status = response.status;
  throw error;
}

export function field(key,label,type="text",value="",extra="") {
  return `<label class="field"><span>${esc(label)}</span><input type="${type}" name="${key}" value="${esc(value)}" ${extra}></label>`;
}
export function select(key,label,values,current="") {
  const options = Object.entries(values).map(([key,title]) =>
    `<option value="${esc(key)}" ${current===key?"selected":""}>${esc(title)}</option>`);
  return `<label class="field"><span>${esc(label)}</span><select name="${key}">${options.join("")}</select></label>`;
}
export const button = (label, action, primary=false) =>
  `<button type="button" class="button button-${primary?"primary":"outline"}" data-action="${esc(action)}">${esc(label)}</button>`;

export function errorBox(error,root=document) {
  const box = $("[role=alert]",root) || $("[role=alert]");
  box.textContent = error.message;
  box.hidden = false;
  box.scrollIntoView({block:"nearest"});
}

export function form(node, fields, submit, handler) {
  node.innerHTML = fields + `<p class="form-error" role="alert" hidden></p>
    <button class="button button-primary" type="submit">${esc(submit)}</button>`;
  node.onsubmit = async e => {
    e.preventDefault();
    const btn = $("button[type=submit]",node);
    if (btn.disabled) return;
    btn.disabled = true;
    $("[role=alert]",node).hidden = true;
    const values = Object.fromEntries(new FormData(node));
    try {
      for (const input of node.querySelectorAll("input[type=datetime-local]")) {
        values[input.name] = input.value ? new Date(input.value).toISOString() : null;
      }
      await handler(values);
    } catch (error) { errorBox(error,node); }
    finally { btn.disabled = false; }
  };
}

export function dialog(title,fields,submit,handler) {
  const panel = document.createElement("dialog");
  panel.setAttribute("aria-label",title);
  panel.innerHTML = `<div class="line"><h2>${esc(title)}</h2><button class="close" aria-label="Закрыть">×</button></div><form class="auth-form"></form>`;
  document.body.append(panel);
  panel.onclose = () => panel.remove();
  $(".close",panel).onclick = () => panel.close();
  form($("form",panel),fields,submit,async data => {await handler(data); panel.close();});
  panel.showModal();
  return panel;
}

export function actions(root, handlers) {
  root.addEventListener("click", async e => {
    const target = e.target.closest("[data-action]");
    if (!target || target.disabled) return;
    const [key,id] = target.dataset.action.split(":");
    if (!Object.hasOwn(handlers,key)) return;
    // У вложенных разделов карточки есть собственные команды редактирования.
    e.stopPropagation();
    target.disabled = true;
    try { await handlers[key](id,target); }
    catch (err) { errorBox(err,root); }
    finally { target.disabled = false; }
  });
}

export async function pages(path, root, render) {
  let cursor = "";
  const load = async () => {
    const result = await api(path + (cursor ? (path.includes("?")?"&":"?")+"cursor="+encodeURIComponent(cursor) : ""));
    if (!cursor) root.innerHTML = "";
    if (!result.items.length && !cursor) root.innerHTML = '<p class="muted">Записей пока нет.</p>';
    for (const item of result.items) root.insertAdjacentHTML("beforeend",render(item));
    cursor = result.next_cursor;
    if (!cursor) return;
    const more = document.createElement("button");
    more.className = "button button-outline";
    more.textContent = "Показать ещё";
    more.onclick = async () => {
      more.disabled = true;
      try { await load(); more.remove(); }
      catch (err) { more.disabled=false; errorBox(err); }
    };
    root.append(more);
  };
  await load();
}
