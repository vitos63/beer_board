const from = document.querySelector("#from");
const to = document.querySelector("#to");
const swap = document.querySelector("#swap");
const refresh = document.querySelector("#refresh");
const addUser = document.querySelector("#add-user");
const dialog = document.querySelector("dialog");
const userForm = document.querySelector("#user-form");
const recordForm = document.querySelector("#record-form");
const userError = document.querySelector("#user-error");
const recordError = document.querySelector("#record-error");
const empty = document.querySelector("#empty");
const notice = document.querySelector("#notice");
const template = document.querySelector("#record");
const dateFormat = new Intl.DateTimeFormat("ru-RU", {
  day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit"
});

let users = [];
let records = [];
let noticeTimer;

async function request(path, data) {
  const response = await fetch(path, data && {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data)
  });
  if (!response.ok) throw new Error(String(response.status));
  return response.json();
}

function notify(message) {
  clearTimeout(noticeTimer);
  notice.textContent = message;
  noticeTimer = setTimeout(() => { notice.textContent = ""; }, 3000);
}

function setBusy(busy) {
  refresh.disabled = addUser.disabled = userForm.querySelector("button").disabled = busy;
  from.disabled = to.disabled = busy || users.length === 0;
  swap.disabled = recordForm.querySelector(".primary").disabled = busy || users.length < 2;
}

function render() {
  const names = new Map();
  for (const { ID, Username } of users) {
    names.set(ID, Username || "Участник №" + ID);
  }
  for (const select of [from, to]) {
    const previous = select.value;
    select.options.length = 1;
    for (const [id, name] of names) {
      select.add(new Option(name, id));
    }
    if (names.has(Number(previous))) select.value = previous;
  }

  document.querySelector("#count").textContent = records.length;
  empty.hidden = records.length > 0;
  empty.querySelector("strong").textContent = "Записей пока нет";
  empty.querySelector("p").textContent = [
    "Добавьте двух участников, чтобы сделать первую запись.",
    "Добавьте ещё одного участника, чтобы сделать первую запись."
  ][users.length] ?? "Выберите участников и нажмите «Записать».";

  const list = document.querySelector("#records");
  list.replaceChildren();
  for (const { FromId, ToId, CreatedAt } of records) {
    const row = template.content.cloneNode(true);
    const people = row.querySelectorAll(".person");
    for (const [index, id] of [FromId, ToId].entries()) {
      const name = names.get(id) || "Участник №" + id;
      people[index].querySelector("bdi").textContent = name;
      people[index].querySelector(".avatar").textContent = Array.from(name)[0].toUpperCase();
    }
    const time = row.querySelector("time");
    time.dateTime = CreatedAt;
    time.textContent = dateFormat.format(new Date(CreatedAt));
    list.append(row);
  }
}

async function loadBoard() {
  setBusy(true);
  recordError.textContent = "";
  try {
    [users, records] = await Promise.all([request("/users"), request("/records")]);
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
swap.onclick = () => {
  [from.value, to.value] = [to.value, from.value];
  recordError.textContent = "";
};
recordForm.onchange = () => { recordError.textContent = ""; };
recordForm.onsubmit = async (event) => {
  event.preventDefault();
  if (from.value === to.value) {
    recordError.textContent = "Выберите двух разных участников.";
    return;
  }
  setBusy(true);
  recordError.textContent = "";
  try {
    const record = await request("/records", {
      from_id: Number(from.value), to_id: Number(to.value)
    });
    records.unshift(record);
    recordForm.reset();
    render();
    notify("Запись добавлена");
  } catch {
    recordError.textContent = "Не удалось сохранить запись. Попробуйте ещё раз.";
  } finally {
    setBusy(false);
  }
};

addUser.onclick = () => dialog.showModal();
document.querySelector("#close").onclick = () => dialog.close();
dialog.onclose = () => {
  userForm.reset();
  userError.textContent = "";
};
userForm.onsubmit = async (event) => {
  event.preventDefault();
  const username = userForm.elements.username.value.trim();
  if (!username || users.some(user => user.Username === username)) {
    userError.textContent = username ? "Это имя уже занято." : "Введите имя.";
    return;
  }
  setBusy(true);
  userError.textContent = "";
  try {
    const user = await request("/users", { username, password: userForm.elements.password.value });
    users.push(user);
    render();
    if (!from.value) from.value = user.ID;
    else to.value = user.ID;
    recordError.textContent = "";
    dialog.close();
    notify("Участник добавлен");
  } catch {
    userError.textContent = "Не удалось добавить участника. Попробуйте ещё раз.";
  } finally {
    setBusy(false);
  }
};

loadBoard();
