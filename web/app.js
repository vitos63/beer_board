const to = document.querySelector("#to");
const refresh = document.querySelector("#refresh");
const register = document.querySelector("#register");
const account = document.querySelector("#account");
const logout = document.querySelector("#logout");
const loginForm = document.querySelector("#login-form");
const addUser = document.querySelector("#add-user");
const dialog = document.querySelector("dialog");
const userForm = document.querySelector("#user-form");
const recordForm = document.querySelector("#record-form");
const userError = document.querySelector("#user-error");
const entryError = document.querySelector("#entry-error");
const empty = document.querySelector("#empty");
const notice = document.querySelector("#notice");
const template = document.querySelector("#record");
const dateFormat = new Intl.DateTimeFormat("ru-RU", {
  day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit"
});

let users = [];
let records = [];
let noticeTimer;
const sessionKey = "beer-board.session";
let session = null;

async function request(path, options) {
  const response = await fetch(path, options);
  if (!response.ok) throw response;
  return response;
}

function post(path, data, token) {
  const headers = {};
  if (data) headers["Content-Type"] = "application/json";
  if (token) headers["Bearer-Token"] = token;
  return request(path, { method: "POST", headers, body: JSON.stringify(data) });
}

async function getJSON(path) {
  const response = await request(path);
  return response.json();
}

function setSession(next) {
  session = next;
  try {
    if (session) sessionStorage.setItem(sessionKey, JSON.stringify(session));
    else sessionStorage.removeItem(sessionKey);
  } catch {
    // Если хранилище недоступно, сессия живёт до перезагрузки страницы.
  }
  loginForm.reset();
  recordForm.reset();
  entryError.textContent = "";
  loginForm.hidden = register.hidden = Boolean(session);
  recordForm.hidden = account.hidden = !session;
  document.querySelector("#entry-heading").textContent = session ? "Новая запись" : "Вход в журнал";
  account.querySelector("bdi").textContent = session?.username ?? "";
  account.querySelector(".avatar").textContent = session ? initial(session.username) : "";
}

function initial(name) {
  return Array.from(name)[0].toUpperCase();
}

function notify(message) {
  clearTimeout(noticeTimer);
  notice.textContent = message;
  noticeTimer = setTimeout(() => { notice.textContent = ""; }, 3000);
}

function setBusy(busy) {
  for (const button of document.querySelectorAll("button")) button.disabled = busy;
  for (const input of document.querySelectorAll("input")) input.readOnly = busy;
  to.disabled = busy || !session || to.options.length < 2;
  recordForm.querySelector(".primary").disabled = to.disabled;
}

function render() {
  const names = new Map();
  const previous = to.value;
  to.options.length = 1;
  for (const { ID, Username } of users) {
    const name = Username || "Участник №" + ID;
    names.set(ID, name);
    if (session && Username !== session.username) {
      to.add(new Option(name, ID, false, String(ID) === previous));
    }
  }
  to.options[0].textContent = to.options.length > 1 ? "Выберите имя" : "Нет получателей";

  document.querySelector("#count").textContent = records.length;
  empty.hidden = records.length > 0;
  empty.querySelector("strong").textContent = "Записей пока нет";
  let hint = "Войдите или зарегистрируйтесь, чтобы сделать первую запись.";
  if (session) {
    hint = to.options.length > 1 ? "Выберите получателя и нажмите «Записать»."
      : "Добавьте ещё одного участника, чтобы сделать первую запись.";
  }
  empty.querySelector("p").textContent = hint;

  const list = document.querySelector("#records");
  list.replaceChildren();
  for (const { FromId, ToId, CreatedAt } of records) {
    const row = template.content.cloneNode(true);
    const people = row.querySelectorAll(".person");
    for (const [index, id] of [FromId, ToId].entries()) {
      const name = names.get(id) || "Участник №" + id;
      people[index].querySelector("bdi").textContent = name;
      people[index].querySelector(".avatar").textContent = initial(name);
    }
    const time = row.querySelector("time");
    time.dateTime = CreatedAt;
    time.textContent = dateFormat.format(new Date(CreatedAt));
    list.append(row);
  }
}

async function loadBoard() {
  setBusy(true);
  try {
    [users, records] = await Promise.all([getJSON("/users"), getJSON("/records")]);
    records.sort((a, b) => b.ID - a.ID);
    render();
  } catch {
    if (records.length) {
      notify("Не удалось обновить данные");
    } else {
      empty.querySelector("strong").textContent = "Не удалось загрузить данные";
      empty.querySelector("p").textContent = "Проверьте соединение и нажмите «Обновить».";
    }
  } finally {
    setBusy(false);
  }
}

refresh.onclick = loadBoard;
recordForm.onchange = () => { entryError.textContent = ""; };
recordForm.onsubmit = async (event) => {
  event.preventDefault();
  if (!session || !to.value || to.disabled) return;
  setBusy(true);
  entryError.textContent = "";
  try {
    const response = await post("/records", { to_id: Number(to.value) }, session.token);
    records.unshift(await response.json());
    recordForm.reset();
    render();
    notify("Запись добавлена");
  } catch (error) {
    if (error.status === 401) {
      signOut();
      entryError.textContent = "Сессия завершена. Войдите снова.";
    } else {
      entryError.textContent = "Не удалось сохранить запись. Попробуйте ещё раз.";
    }
  } finally {
    setBusy(false);
  }
};

function signOut() {
  setSession(null);
  render();
  loginForm.elements.username.focus();
}

logout.onclick = async () => {
  setBusy(true);
  try {
    await post("/logout", undefined, session.token);
    signOut();
    notify("Вы вышли из аккаунта");
  } catch (error) {
    if (error.status === 401) signOut();
    else entryError.textContent = "Не удалось выйти. Проверьте соединение и повторите попытку.";
  } finally {
    setBusy(false);
  }
};

register.onclick = addUser.onclick = () => {
  document.querySelector("#user-heading").textContent = session ? "Новый участник" : "Регистрация";
  userForm.querySelector("button").textContent = session ? "Добавить участника" : "Зарегистрироваться";
  dialog.showModal();
};
document.querySelector("#close").onclick = () => dialog.close();
dialog.onclose = () => {
  userForm.reset();
  userError.textContent = "";
};

function credentialsFor(form, message) {
  const username = form.elements.username.value.trim();
  if (!username) {
    message.textContent = "Введите имя.";
    form.elements.username.focus();
    return;
  }
  message.textContent = "";
  return { username, password: form.elements.password.value };
}

async function signIn(credentials) {
  const response = await post("/login", credentials);
  const token = response.headers.get("Bearer-Token");
  if (!token) throw new Error("Missing session token");
  setSession({ username: credentials.username, token });
  render();
  await loadBoard();
}

loginForm.onsubmit = async (event) => {
  event.preventDefault();
  const credentials = credentialsFor(loginForm, entryError);
  if (!credentials) return;
  setBusy(true);
  try {
    await signIn(credentials);
  } catch (error) {
    entryError.textContent = error.status === 401 ? "Неверное имя или пароль."
      : "Не удалось войти. Попробуйте ещё раз.";
  } finally {
    setBusy(false);
  }
};

userForm.onsubmit = async (event) => {
  event.preventDefault();
  const credentials = credentialsFor(userForm, userError);
  if (!credentials) return;
  if (users.some(user => user.Username === credentials.username)) {
    userError.textContent = "Это имя уже занято.";
    return;
  }
  setBusy(true);
  try {
    const response = await post("/users", credentials);
    const user = await response.json();
    users.push(user);
    dialog.close();
    if (session) {
      render();
      to.value = user.ID;
      entryError.textContent = "";
      notify("Участник добавлен");
      return;
    }

    try {
      await signIn(credentials);
      notify("Регистрация завершена");
    } catch {
      loginForm.elements.username.value = credentials.username;
      loginForm.elements.password.value = "";
      entryError.textContent = "Аккаунт создан. Введите пароль, чтобы войти.";
    }
  } catch {
    userError.textContent = "Не удалось создать аккаунт. Попробуйте ещё раз.";
  } finally {
    setBusy(false);
  }
};

try {
  const saved = JSON.parse(sessionStorage.getItem(sessionKey));
  if (saved?.username && saved.token) setSession(saved);
} catch {
  setSession(null);
}
loadBoard();
