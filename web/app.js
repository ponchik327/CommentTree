'use strict';

let curPage  = 1;
let totPages = 1;
let mode     = 'all'; // 'all' | 'search' | 'id'

/* ── utilities ───────────────────────────────────────────── */

function esc(s) {
  return String(s)
    .replace(/&/g,'&amp;').replace(/</g,'&lt;')
    .replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}

function timeAgo(iso) {
  const d = Math.floor((Date.now() - new Date(iso)) / 1000);
  if (d < 60)    return d + ' сек. назад';
  if (d < 3600)  return Math.floor(d/60) + ' мин. назад';
  if (d < 86400) return Math.floor(d/3600) + ' ч. назад';
  return Math.floor(d/86400) + ' д. назад';
}

document.addEventListener('click', () => {
  document.querySelectorAll('.dropdown.open').forEach(d => d.classList.remove('open'));
});

/* ── rendering ───────────────────────────────────────────── */

function renderComments(list) {
  const sec = document.getElementById('comments-section');

  if (!list || list.length === 0) {
    sec.innerHTML = '<div class="empty">Комментариев нет</div>';
    return;
  }

  sec.innerHTML = '';
  list.forEach(c => sec.appendChild(buildEl(c)));
}

function buildEl(c) {
  const depth = c.depth || 0;
  const div   = document.createElement('div');

  div.className        = 'comment' + (depth === 0 ? ' root' : '');
  div.dataset.id       = c.id;
  div.dataset.depth    = depth;
  div.style.marginLeft = (depth * 22) + 'px';

  div.innerHTML = `
    <div class="c-header">
      <div style="min-width:0">
        <div class="c-meta">#${c.id} &bull; глубина&nbsp;${depth} &bull; ${timeAgo(c.created_at)}</div>
        <div class="c-body">${esc(c.body)}</div>
      </div>
      <div class="menu-wrap">
        <button class="menu-btn" onclick="toggleMenu(event,this)" title="Действия">&#8943;</button>
        <div class="dropdown">
          <button class="dd-item"     onclick="openReply(${c.id})">Ответить</button>
          <button class="dd-item del" onclick="delComment(${c.id})">Удалить</button>
        </div>
      </div>
    </div>
    <div class="reply-form" id="rf-${c.id}">
      <textarea placeholder="Текст ответа…"></textarea>
      <div class="reply-btns">
        <button class="btn-primary btn-sm" onclick="submitReply(${c.id},${depth})">Отправить</button>
        <button class="btn-reset   btn-sm" onclick="closeReply(${c.id})">Отмена</button>
      </div>
    </div>`;

  return div;
}

function toggleMenu(e, btn) {
  e.stopPropagation();
  const dd   = btn.nextElementSibling;
  const open = dd.classList.contains('open');
  document.querySelectorAll('.dropdown.open').forEach(d => d.classList.remove('open'));
  if (!open) dd.classList.add('open');
}

/* ── pagination ──────────────────────────────────────────── */

function renderPagination(page, total) {
  const pg = document.getElementById('pagination');

  if (mode !== 'all' || total <= 1) {
    pg.classList.remove('visible');
    return;
  }

  pg.classList.add('visible');
  document.getElementById('pg-info').textContent = `Страница ${page} из ${total}`;
  document.getElementById('pg-prev').disabled = page <= 1;
  document.getElementById('pg-next').disabled = page >= total;
}

/* ── API ─────────────────────────────────────────────────── */

async function loadPage(page) {
  if (page < 1 || page > totPages) return;

  mode    = 'all';
  curPage = page;

  document.getElementById('search-q').value  = '';
  document.getElementById('search-id').value = '';

  try {
    const res  = await fetch(`/comments/?page=${page}`);
    const data = await res.json();

    if (!res.ok) { showErr(data.error); return; }

    totPages = data.total_pages || 1;
    renderComments(data.comments);
    renderPagination(curPage, totPages);
  } catch { showErr('Ошибка загрузки'); }
}

async function doSearch() {
  const q = document.getElementById('search-q').value.trim();
  if (!q) return;

  mode = 'search';

  try {
    const res  = await fetch('/comments/search?q=' + encodeURIComponent(q));
    const data = await res.json();

    if (!res.ok) { showErr(data.error); return; }

    renderComments(data.comments);
    document.getElementById('pagination').classList.remove('visible');
  } catch { showErr('Ошибка поиска'); }
}

async function doFindById() {
  const id = parseInt(document.getElementById('search-id').value, 10);
  if (!id || id < 1) return;

  mode = 'id';

  try {
    const res  = await fetch(`/comments/${id}`);
    const data = await res.json();

    if (!res.ok) { showErr(data.error); return; }

    renderComments(data.comments);
    document.getElementById('pagination').classList.remove('visible');
  } catch { showErr('Ошибка загрузки'); }
}

async function addRoot() {
  const body  = document.getElementById('new-body').value.trim();
  const errEl = document.getElementById('add-err');
  errEl.textContent = '';

  if (!body) { errEl.textContent = 'Введите текст'; return; }

  try {
    const res  = await fetch('/comments/', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({body}),
    });
    const data = await res.json();

    if (!res.ok) { errEl.textContent = data.error; return; }

    document.getElementById('new-body').value = '';

    if (mode === 'all') {
      const sec = document.getElementById('comments-section');
      const emp = sec.querySelector('.empty');
      if (emp) sec.innerHTML = '';
      sec.appendChild(buildEl(data));
    }
  } catch { errEl.textContent = 'Ошибка создания'; }
}

function openReply(id) {
  document.querySelectorAll('.reply-form.open').forEach(f => {
    f.classList.remove('open');
    f.querySelector('textarea').value = '';
  });

  const rf = document.getElementById('rf-' + id);
  if (rf) { rf.classList.add('open'); rf.querySelector('textarea').focus(); }
}

function closeReply(id) {
  const rf = document.getElementById('rf-' + id);
  if (rf) { rf.classList.remove('open'); rf.querySelector('textarea').value = ''; }
}

async function submitReply(parentId, parentDepth) {
  const rf   = document.getElementById('rf-' + parentId);
  const body = rf.querySelector('textarea').value.trim();
  if (!body) return;

  try {
    const res  = await fetch('/comments/?parent=' + parentId, {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({body}),
    });
    const data = await res.json();

    if (!res.ok) { alert(data.error); return; }

    closeReply(parentId);

    const parentEl = document.querySelector(`.comment[data-id="${parentId}"]`);
    if (!parentEl) return;

    const parentDepth = parseInt(parentEl.dataset.depth, 10);
    let   anchor      = parentEl.nextSibling;
    while (anchor && parseInt(anchor.dataset.depth, 10) > parentDepth) {
      anchor = anchor.nextSibling;
    }
    parentEl.parentNode.insertBefore(buildEl(data), anchor);
  } catch { alert('Ошибка отправки'); }
}

async function delComment(id) {
  try {
    const res = await fetch('/comments/' + id, {method: 'DELETE'});

    if (res.status === 204) {
      const el    = document.querySelector(`.comment[data-id="${id}"]`);
      if (!el) return;

      const depth = parseInt(el.dataset.depth, 10);
      const rem   = [el];
      let   next  = el.nextSibling;

      while (next && parseInt(next.dataset.depth, 10) > depth) {
        rem.push(next);
        next = next.nextSibling;
      }

      rem.forEach(e => e.remove());
    } else {
      const data = await res.json();
      alert(data.error || 'Ошибка удаления');
    }
  } catch { alert('Ошибка удаления'); }
}

function showErr(msg) {
  document.getElementById('comments-section').innerHTML =
    `<div class="empty" style="color:#e05252">${esc(msg || 'Ошибка')}</div>`;
}

/* ── init ────────────────────────────────────────────────── */
loadPage(1);
