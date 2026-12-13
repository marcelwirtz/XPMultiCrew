// Pilot quiz page (companion/quiz.go): 10 questions per round with a 20 s
// timer; a right answer is worth 100 points plus up to 50 for speed. The
// round code gives the same questions to everyone who plays it, so two
// buddies can compare points. Loaded the first time the page opens.
import { GetQuizStats, NewQuizRound, SaveQuizResult } from '../wailsjs/go/main/App';

const $ = (id) => document.getElementById(id);
const kSeconds = 20;
const kRightPoints = 100;
const kSpeedPoints = 50;

let quiz = null;
let index = 0;
let points = 0;
let answers = []; // per question: { chosen, right, points }
let started = 0;
let timer = null;

function esc(text) {
  return String(text ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
}

function setMessage(text, isError) {
  const el = $('quiz-message');
  el.style.display = text ? '' : 'none';
  el.className = `status${isError ? ' err' : ''}`;
  el.textContent = text || '';
}

function flagOf(iso2) {
  if (!/^[A-Z]{2}$/.test(iso2 || '')) return '🏳';
  return String.fromCodePoint(...[...iso2].map((c) => 0x1f1e6 + c.charCodeAt(0) - 65));
}

function show(which) {
  ['start', 'play', 'end'].forEach((k) => { $(`quiz-${k}`).style.display = k === which ? '' : 'none'; });
}

async function renderStats() {
  let st;
  try {
    st = await GetQuizStats();
  } catch (e) {
    return;
  }
  if (!st.rounds) {
    $('quiz-stats').innerHTML = '';
    return;
  }
  const pct = st.asked ? Math.round((st.correct / st.asked) * 100) : 0;
  const recent = st.recent.map((r) => `${esc(r.code)}: ${r.points.toLocaleString()} (${r.correct}/${r.total})`).join(' · ');
  $('quiz-stats').innerHTML = `<div class="quiz-stat-row">
      <div><b>${st.rounds}</b>rounds</div>
      <div><b>${st.best ? st.best.points.toLocaleString() : '–'}</b>best${st.best ? ` (${esc(st.best.code)})` : ''}</div>
      <div><b>${pct}%</b>right answers</div>
    </div>
    <div class="hint">Recent: ${recent}</div>`;
}

// --- Playing -------------------------------------------------------------------------

function diagramSvg(lines) {
  const pad = 0.08;
  const s = 1 - 2 * pad;
  const ls = lines.map((l) => `<line x1="${pad + l[0] * s}" y1="${pad + l[1] * s}" x2="${pad + l[2] * s}" y2="${pad + l[3] * s}"/>`).join('');
  return `<svg viewBox="0 0 1 1"><g stroke="#d7dbe0" stroke-width="0.028" stroke-linecap="square">${ls}</g>
    <text x="0.93" y="0.1" fill="#8b93a1" font-size="0.06" text-anchor="middle">N</text>
    <path d="M0.93 0.12 L0.91 0.18 L0.95 0.18 Z" fill="#8b93a1"/></svg>`;
}

function renderDetail(q) {
  switch (q.kind) {
    case 'metar': return `<div class="metar">${esc(q.detail)}</div>`;
    case 'diagram': return diagramSvg(q.diagram || []);
    case 'flag': return `<div class="flag">${flagOf(q.detail)}</div>`;
    default: return q.detail ? `<div class="big">${esc(q.detail)}</div>` : '';
  }
}

function tick() {
  const left = Math.max(0, kSeconds - (performance.now() - started) / 1000);
  const bar = $('quiz-timer-bar');
  bar.style.width = `${(left / kSeconds) * 100}%`;
  bar.classList.toggle('low', left < 5);
  if (left <= 0) answer(-1);
}

function renderQuestion() {
  const q = quiz.questions[index];
  $('quiz-round').textContent = quiz.code;
  $('quiz-count').textContent = `Question ${index + 1} of ${quiz.questions.length}`;
  $('quiz-points').textContent = `${points.toLocaleString()} points`;
  $('quiz-prompt').textContent = q.prompt;
  $('quiz-detail').innerHTML = renderDetail(q);
  $('quiz-options').innerHTML = q.options.map((o, i) => `<button type="button" data-i="${i}">${esc(o)}</button>`).join('');
  $('quiz-explain').innerHTML = '';
  $('quiz-next').style.display = 'none';
  started = performance.now();
  clearInterval(timer);
  timer = setInterval(tick, 100);
  tick();
}

function answer(chosen) {
  if (answers.length > index) return; // already answered
  clearInterval(timer);
  const q = quiz.questions[index];
  const right = chosen === q.answer;
  const left = Math.max(0, kSeconds - (performance.now() - started) / 1000);
  const got = right ? kRightPoints + Math.round((kSpeedPoints * left) / kSeconds) : 0;
  points += got;
  answers.push({ chosen, right, points: got });
  document.querySelectorAll('#quiz-options button').forEach((b) => {
    const i = Number(b.dataset.i);
    b.disabled = true;
    if (i === q.answer) b.classList.add('right');
    else if (i === chosen) b.classList.add('wrong');
  });
  const head = chosen < 0 ? "<b>Time's up!</b> " : right ? `<b>Right! +${got}</b> ` : '<b>Not quite.</b> ';
  $('quiz-explain').innerHTML = head + esc(q.explain);
  $('quiz-points').textContent = `${points.toLocaleString()} points`;
  $('quiz-next').textContent = index + 1 < quiz.questions.length ? 'Next' : 'See result';
  $('quiz-next').style.display = '';
}

async function finish() {
  const correct = answers.filter((a) => a.right).length;
  const total = quiz.questions.length;
  try {
    await SaveQuizResult({ code: quiz.code, points, correct, total, at: 0 });
  } catch (e) {
    // not saved - the round still counts on screen
  }
  const verdict = correct === total ? 'Perfect round - ace!' : correct >= 8 ? 'Excellent, captain.' : correct >= 5 ? 'Solid - ready for the checkride.' : 'Back to the books, cadet.';
  $('quiz-final').innerHTML = `<div class="pts">${points.toLocaleString()} points</div>
    <div>${correct} of ${total} right · ${esc(verdict)}</div>
    <div class="hint">Round ${esc(quiz.code)} - give your buddy the code, they get exactly the same questions.</div>`;
  $('quiz-review').innerHTML = quiz.questions.map((q, i) => {
    const a = answers[i] || { chosen: -1, right: false };
    return `<div class="quiz-rev"><span class="${a.right ? 'ok' : 'no'}">${a.right ? '✓' : '✗'}</span>
      <span>${esc(q.prompt)}${q.detail && q.kind !== 'flag' && q.kind !== 'diagram' ? ` <code>${esc(q.detail)}</code>` : ''} → <b>${esc(q.options[q.answer])}</b></span></div>`;
  }).join('');
  show('end');
}

async function start(code) {
  setMessage('');
  try {
    quiz = await NewQuizRound(code);
  } catch (e) {
    setMessage(String(e), true);
    return;
  }
  index = 0;
  points = 0;
  answers = [];
  show('play');
  renderQuestion();
}

function backToStart() {
  clearInterval(timer);
  show('start');
  renderStats();
}

// --- Events ---------------------------------------------------------------------------

$('quiz-new').addEventListener('click', () => start(''));
$('quiz-join').addEventListener('click', () => {
  const code = $('quiz-code').value.trim();
  if (code) start(code);
});
$('quiz-code').addEventListener('keydown', (e) => {
  if (e.key === 'Enter') $('quiz-join').click();
});
$('quiz-options').addEventListener('click', (e) => {
  const b = e.target.closest('button[data-i]');
  if (b && !b.disabled) answer(Number(b.dataset.i));
});
document.addEventListener('keydown', (e) => {
  if ($('quiz-play').style.display === 'none' || !$('page-quiz').classList.contains('active')) return;
  if (e.target.tagName === 'INPUT') return;
  if (['1', '2', '3', '4'].includes(e.key) && answers.length === index) answer(Number(e.key) - 1);
  if ((e.key === 'Enter' || e.key === ' ') && answers.length > index) {
    e.preventDefault();
    $('quiz-next').click();
  }
});
$('quiz-next').addEventListener('click', () => {
  index++;
  if (index < quiz.questions.length) renderQuestion();
  else finish();
});
$('quiz-quit').addEventListener('click', () => {
  if (confirm('Quit this round? It won\'t be saved.')) backToStart();
});
$('quiz-again').addEventListener('click', () => start(''));
$('quiz-back').addEventListener('click', backToStart);
$('quiz-copy').addEventListener('click', async () => {
  const correct = answers.filter((a) => a.right).length;
  const text = `✈ XPMultiCrew pilot quiz ${quiz.code}: ${points.toLocaleString()} points, ${correct}/${quiz.questions.length} right - can you beat it? (Quiz → "Play this round" → ${quiz.code})`;
  try {
    await navigator.clipboard.writeText(text);
    setMessage('Result copied - paste it to your buddy.');
  } catch (e) {
    prompt('Copy this for your buddy:', text);
  }
});

export function showQuiz() {
  if ($('quiz-play').style.display === 'none' && $('quiz-end').style.display === 'none') {
    show('start');
    renderStats();
  }
}
