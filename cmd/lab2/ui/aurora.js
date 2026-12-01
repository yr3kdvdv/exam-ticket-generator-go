const $ = (selector) => document.querySelector(selector);
const win = $("#win");
const selection = $("#selection");
const result = $("#result");
const groups = $(".seg");
const wheel = $(".wheel");
const list = $(".wl");
const generate = $("#go");
const hint = $("#hint");
const questions = $("#qs");
const close = $("#close");
const motion = matchMedia("(prefers-reduced-motion: reduce)");

let source = { groups: [], problem: "", warnings: 0 };
let group = null;
let student = -1;
let busy = false;
let settleTimer;
let painted = [];

function updateHint(error = "") {
  const ready = group && student >= 0 && !source.problem;
  generate.disabled = !ready || busy;
  groups.inert = busy;
  wheel.inert = busy;
  generate.textContent = busy
    ? "Сохраняю билет…"
    : error && error !== source.problem
      ? "Повторить сохранение"
      : "Сгенерировать билет";
  hint.classList.toggle("error", Boolean(error || source.problem));
  if (error || source.problem) hint.textContent = error || source.problem;
  else if (busy) hint.textContent = "Записываю результат в results.xlsx";
  else if (!group) hint.textContent = "Выберите группу и студента";
  else if (!group.students.length)
    hint.textContent = "В этой группе нет студентов";
  else if (!ready) hint.textContent = "Прокрутите барабан до студента";
  else
    hint.textContent = source.warnings
      ? `Готово к выдаче · пропущено билетов: ${source.warnings}`
      : "Готово к выдаче";
}

function alignGroupPill() {
  const button = groups.querySelector('[aria-checked="true"]');
  groups.style.setProperty("--o", button ? 1 : 0);
  if (!button) return;
  groups.style.setProperty("--x", `${button.offsetLeft}px`);
  groups.style.setProperty("--pill-width", `${button.offsetWidth}px`);
}

function chooseGroup(button) {
  const nextGroup = source.groups[Number(button.dataset.index)];
  if (busy || group === nextGroup) return;
  clearTimeout(settleTimer);
  group = nextGroup;
  student = -1;

  for (const sibling of groups.querySelectorAll("button")) {
    sibling.setAttribute("aria-checked", String(sibling === button));
    sibling.tabIndex = sibling === button ? 0 : -1;
  }
  alignGroupPill();

  const options = ["Выберите студента", ...group.students].map(
    (name, index) => {
      const option = document.createElement("li");
      const text = document.createElement("span");
      text.textContent = name;
      option.id = `student-${index}`;
      option.dataset.index = index;
      option.title = name;
      option.setAttribute("role", "option");
      option.classList.toggle("ph", index === 0);
      option.append(text);
      return option;
    },
  );
  list.replaceChildren(...options);
  list.scrollTop = 0;
  list.tabIndex = group.students.length ? 0 : -1;
  list.setAttribute("aria-disabled", String(!group.students.length));
  wheel.classList.toggle("off", !group.students.length);
  $("#lock").textContent = "В группе пока нет студентов";
  painted = [];
  settleWheel();
}

function loadGroups() {
  source.groups.forEach((entry, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.dataset.index = index;
    button.textContent = entry.name;
    button.title = entry.name;
    button.setAttribute("role", "radio");
    button.setAttribute("aria-checked", "false");
    button.tabIndex = index === 0 ? 0 : -1;
    groups.append(button);
  });
  if (!source.groups.length) groups.parentElement.hidden = true;
  updateHint();
  document.fonts.ready.then(alignGroupPill);
}

function rowHeight() {
  return list.firstElementChild?.offsetHeight || 56;
}

function wheelIndex() {
  return Math.min(
    list.children.length - 1,
    Math.round(list.scrollTop / rowHeight()),
  );
}

function paintWheel() {
  for (const option of painted) {
    option.style.removeProperty("transform");
    option.style.removeProperty("opacity");
  }
  painted = [];
  const position = list.scrollTop / rowHeight();
  const index = Math.round(position);
  for (
    let i = Math.max(0, index - 2);
    i <= Math.min(list.children.length - 1, index + 2);
    i++
  ) {
    const option = list.children[i];
    const offset = i - position;
    option.style.transform = `perspective(260px) rotateX(${-offset * 30}deg) scale(${1 - Math.abs(offset) * 0.08})`;
    option.style.opacity = Math.max(0.25, 1 - Math.abs(offset) * 0.35);
    painted.push(option);
  }
}

function settleWheel() {
  clearTimeout(settleTimer);
  const index = wheelIndex();
  const option = list.children[index];
  list
    .querySelector('[aria-selected="true"]')
    ?.setAttribute("aria-selected", "false");
  if (option) {
    option.setAttribute("aria-selected", "true");
    list.setAttribute("aria-activedescendant", option.id);
  }
  student = index - 1;
  paintWheel();
  updateHint();
}

function scrollToStudent(index) {
  list.scrollTo({
    top: index * rowHeight(),
    behavior: motion.matches ? "instant" : "smooth",
  });
}

function renderTicket(ticket) {
  const number = $("#number");
  number.setAttribute("aria-label", ticket.number);
  number.classList.toggle("compact", ticket.number.length > 5);
  number.replaceChildren(
    ...Array.from(ticket.number, (digit) => {
      const item = document.createElement("span");
      item.textContent = digit;
      item.setAttribute("aria-hidden", "true");
      return item;
    }),
  );
  $("#wName").textContent = ticket.student;
  $("#wGroup").textContent = ticket.group;
  $("#repeat").hidden = !ticket.repeated;
  questions.replaceChildren(
    ...ticket.questions.map((question, index) => {
      const row = document.createElement("li");
      const marker = document.createElement("span");
      const text = document.createElement("span");

      row.style.setProperty("--i", index);
      marker.className = "k";
      marker.textContent = index + 1;
      marker.setAttribute("aria-hidden", "true");
      text.className = "t";
      text.textContent = question;
      row.append(marker, text);
      return row;
    }),
  );
  questions.scrollTop = 0;
  selection.inert = true;
  result.inert = false;
  win.classList.add("issued");
  requestAnimationFrame(() => close.focus({ preventScroll: true }));
}

async function issue() {
  if (generate.disabled || !result.inert) return;
  busy = true;
  updateHint();
  try {
    const ticket = await window.issueTicket(group.name, student);
    renderTicket(ticket);
    busy = false;
    updateHint();
  } catch (error) {
    busy = false;
    updateHint(
      typeof error === "string"
        ? error
        : error.message || "Не удалось записать results.xlsx",
    );
    generate.focus({ preventScroll: true });
  }
}

function closeTicket() {
  if (result.inert) return;
  win.classList.remove("issued");
  result.inert = true;
  selection.inert = false;
  generate.focus({ preventScroll: true });
}

groups.addEventListener("click", (event) => {
  const button = event.target.closest("button");
  if (button) chooseGroup(button);
});
groups.addEventListener("keydown", (event) => {
  const direction = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 }[
    event.key
  ];
  if (!direction || busy) return;
  const buttons = [...groups.querySelectorAll("button")];
  const index = buttons.indexOf(document.activeElement);
  if (index < 0) return;
  event.preventDefault();
  const next = buttons[(index + direction + buttons.length) % buttons.length];
  chooseGroup(next);
  next.focus();
});
new ResizeObserver(alignGroupPill).observe(groups);

list.addEventListener("scroll", () => {
  paintWheel();
  clearTimeout(settleTimer);
  if (student !== -1) {
    student = -1;
    updateHint();
  }
  settleTimer = setTimeout(settleWheel, 110);
});
list.addEventListener("click", (event) => {
  const option = event.target.closest("li");
  if (option && !busy) scrollToStudent(Number(option.dataset.index));
});
list.addEventListener("keydown", (event) => {
  if (busy) return;
  const index = wheelIndex();
  const last = list.children.length - 1;
  const targets = {
    ArrowUp: index - 1,
    ArrowDown: index + 1,
    Home: 0,
    End: last,
  };
  if (Object.hasOwn(targets, event.key)) {
    event.preventDefault();
    scrollToStudent(Math.max(0, Math.min(last, targets[event.key])));
  } else if (event.key === "Enter") {
    event.preventDefault();
    issue();
  }
});
generate.addEventListener("click", issue);
close.addEventListener("click", closeTicket);
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !result.inert) {
    event.preventDefault();
    closeTicket();
  }
});

async function start() {
  try {
    source = await window.loadCatalog();
    loadGroups();
  } catch {
    source.problem = "Не удалось загрузить списки студентов и билетов.";
    updateHint();
  }
}
start();
