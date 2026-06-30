// ---- Student Page Logic ----
let currentStudent = null;
let currentSession = null;

document.addEventListener('DOMContentLoaded', () => {
    const user = getCurrentUser();
    if (user && user.role === 'student') {
        currentStudent = user;
        showDashboard();
    }

    document.getElementById('loginForm').addEventListener('submit', handleLogin);
    document.getElementById('startExamBtn').addEventListener('click', startExam);
    document.getElementById('endExamBtn').addEventListener('click', endExam);
    document.getElementById('backToDashboardBtn').addEventListener('click', showDashboard);
    document.getElementById('logoutStudentBtn').addEventListener('click', logout);
});

async function handleLogin(e) {
    e.preventDefault();
    const username = document.getElementById('loginNumber').value.trim();
    const password = document.getElementById('loginPassword').value.trim();
    if (!username || !password) return;

    try {
        const data = await API.post('/api/login', { username, password, role: 'student' });
        currentStudent = data.student;
        setCurrentUser(currentStudent);
        showDashboard();
    } catch (err) {
        showError(err.message);
    }
}

function logout() {
    clearCurrentUser();
    currentStudent = null;
    currentSession = null;
    document.getElementById('loginSection').style.display = 'block';
    document.getElementById('dashboardSection').style.display = 'none';
    document.getElementById('examSection').style.display = 'none';
}

async function showDashboard() {
    document.getElementById('loginSection').style.display = 'none';
    document.getElementById('examSection').style.display = 'none';
    document.getElementById('dashboardSection').style.display = 'block';

    const userInfo = document.getElementById('userInfo');
    if (currentStudent) {
        userInfo.textContent = `${currentStudent.name} (${currentStudent.student_number})`;
    }

    await loadRatings();
    await loadSessions();
}

async function loadRatings() {
    try {
        const data = await API.get(`/api/student/ratings?student_id=${currentStudent.id}`);
        const container = document.getElementById('ratingsContainer');
        container.innerHTML = data.ratings.map(r => {
            // Normalize mu to 0-100% for the bar (mu range typically 25-175)
            const pct = Math.max(0, Math.min(100, ((r.mu - 25) / 150) * 100));
            let color = '#f44336';
            if (pct > 60) color = '#4caf50';
            else if (pct > 35) color = '#ff9800';

            return `
                <div class="rating-card">
                    <div class="kp-name">${r.kp_name}</div>
                    <div class="mu-value" style="color:${color}">μ = ${formatNumber(r.mu)}</div>
                    <div class="sigma-value">σ = ${formatNumber(r.sigma)} · 已答 ${r.questions_answered} 题</div>
                    <div class="mu-bar">
                        <div class="mu-bar-fill" style="width:${pct}%"></div>
                    </div>
                </div>
            `;
        }).join('');
    } catch (err) {
        showError('加载评分失败: ' + err.message);
    }
}

async function loadSessions() {
    try {
        const data = await API.get(`/api/student/sessions?student_id=${currentStudent.id}`);
        const container = document.getElementById('sessionsContainer');
        if (data.sessions && data.sessions.length > 0) {
            container.innerHTML = `
                <h3>📋 历史考试记录</h3>
                ${data.sessions.map(s => {
                    const acc = s.total_questions > 0
                        ? ((s.correct_count / s.total_questions) * 100).toFixed(1) : 0;
                    return `
                        <div class="session-item">
                            <div>
                                <strong>${s.started_at}</strong>
                                <span style="color:#999;margin-left:12px;">共${s.total_questions}题</span>
                            </div>
                            <div class="accuracy">${acc}% (${s.correct_count}/${s.total_questions})</div>
                        </div>
                    `;
                }).join('')}
            `;
        }
    } catch (err) {
        // Ignore session loading errors
    }
}

let examTotalQuestions = 10;

async function startExam() {
    document.getElementById('dashboardSection').style.display = 'none';
    document.getElementById('examSection').style.display = 'block';
    document.getElementById('examComplete').style.display = 'none';
    document.getElementById('answerFeedback').style.display = 'none';

    try {
        const data = await API.post('/api/student/exam/start', { student_id: currentStudent.id });
        currentSession = { id: data.session_id };
        examTotalQuestions = data.total_questions || 10;
        document.getElementById('examAnswered').textContent = '0';
        document.getElementById('examCorrect').textContent = '0';
        document.getElementById('examTotal').textContent = examTotalQuestions;

        if (data.question) {
            renderQuestion(data.question, 1);
        } else {
            showExamComplete();
        }
    } catch (err) {
        showError('开始考试失败: ' + err.message);
        showDashboard();
    }
}

function renderQuestion(q, questionNum) {
    currentQuestionId = q.id;
    const card = document.getElementById('questionCard');
    card.style.display = 'block';
    card.dataset.qid = q.id;
    document.getElementById('questionNumber').textContent =
        `第 ${questionNum}/${examTotalQuestions} 题`;
    document.getElementById('questionContent').textContent = q.content;

    const options = [
        { label: 'A', text: q.option_a },
        { label: 'B', text: q.option_b },
        { label: 'C', text: q.option_c },
        { label: 'D', text: q.option_d },
    ];

    document.getElementById('optionsGrid').innerHTML = options.map(o => `
        <button class="option-btn" data-answer="${o.label}">
            <span class="option-label">${o.label}</span>
            <span>${o.text}</span>
        </button>
    `).join('');

    document.querySelectorAll('.option-btn').forEach(btn => {
        btn.addEventListener('click', () => submitAnswer(btn.dataset.answer));
    });
}

async function submitAnswer(answer) {
    // Disable all option buttons
    document.querySelectorAll('.option-btn').forEach(b => b.disabled = true);

    try {
        const data = await API.post('/api/student/exam/answer', {
            session_id: currentSession.id,
            student_id: currentStudent.id,
            question_id: currentQuestionId,
            answer: answer
        });

        showFeedback(data);
        const answered = data.session_stats.total_answered;
        document.getElementById('examAnswered').textContent = answered;
        document.getElementById('examCorrect').textContent = data.session_stats.correct_count;

        if (data.exam_complete) {
            // Exam finished (10 questions reached)
            setTimeout(async () => {
                await API.post('/api/student/exam/end', { session_id: currentSession.id });
                showExamComplete();
            }, 300);
        } else if (data.has_more_questions && data.next_question) {
            setTimeout(() => {
                document.getElementById('answerFeedback').style.display = 'none';
                document.getElementById('questionCard').style.display = 'block';
                renderQuestion(data.next_question, answered + 1);
            }, 300);
        } else {
            setTimeout(() => showExamComplete(), 1500);
        }
    } catch (err) {
        showError('提交答案失败: ' + err.message);
        document.querySelectorAll('.option-btn').forEach(b => b.disabled = false);
    }
}

function showFeedback(data) {
    document.getElementById('questionCard').style.display = 'none';
    const fb = document.getElementById('answerFeedback');
    fb.style.display = 'block';
    fb.className = 'feedback ' + (data.correct ? 'correct' : 'wrong');

    const icon = data.correct ? '✅' : '❌';
    const text = data.correct ? '回答正确！' : `回答错误！正确答案是 ${data.correct_answer}`;

    let deltas = '';
    if (data.ratings_updated) {
        deltas = data.ratings_updated.map(r => {
            const diff = r.mu_after - r.mu_before;
            const arrow = diff > 0 ? '↑' : '↓';
            const deltaColor = diff > 0 ? '#2e7d32' : '#c62828';
            return `<div style="color:${deltaColor}">${r.kp_name}: μ ${formatNumber(r.mu_before)} → ${formatNumber(r.mu_after)} (${arrow}${formatNumber(Math.abs(diff))})</div>`;
        }).join('');
    }

    fb.innerHTML = `<div>${icon} ${text}</div><div class="rating-deltas">${deltas}</div>`;
}

function showExamComplete() {
    document.getElementById('questionCard').style.display = 'none';
    document.getElementById('answerFeedback').style.display = 'none';
    document.getElementById('examComplete').style.display = 'block';
}

async function endExam() {
    if (!currentSession) return;

    try {
        const data = await API.post('/api/student/exam/end', { session_id: currentSession.id });
        document.getElementById('examSummary').textContent =
            `你共回答了 ${data.total_questions} 题，正确 ${data.correct_count} 题，正确率 ${data.accuracy.toFixed(1)}%`;
        currentSession = null;
        showExamComplete();
    } catch (err) {
        showError('结束考试失败: ' + err.message);
    }
}
