// ---- Teacher Page Logic ----
let currentTeacher = null;

document.addEventListener('DOMContentLoaded', () => {
    const user = getCurrentUser();
    if (user && (user.role === 'teacher' || user.role === 'admin')) {
        currentTeacher = user;
        showTeacherDashboard();
    }

    document.getElementById('teacherLoginForm').addEventListener('submit', handleTeacherLogin);
    document.getElementById('logoutTeacherBtn').addEventListener('click', teacherLogout);

    // Tab switching
    document.querySelectorAll('.tab').forEach(tab => {
        tab.addEventListener('click', () => switchView(tab.dataset.view));
    });

    // Modal close
    document.querySelector('.modal-close').addEventListener('click', closeModal);
    document.querySelector('.modal-backdrop').addEventListener('click', closeModal);
});

async function handleTeacherLogin(e) {
    e.preventDefault();
    const username = document.getElementById('teacherLoginNumber').value.trim();
    const password = document.getElementById('teacherLoginPassword').value.trim();
    if (!username || !password) return;

    try {
        const data = await API.post('/api/login', { username, password, role: 'teacher' });
        currentTeacher = data.student || data.teacher;
        setCurrentUser(currentTeacher);
        showTeacherDashboard();
    } catch (err) {
        showError(err.message);
    }
}

function teacherLogout() {
    clearCurrentUser();
    currentTeacher = null;
    document.getElementById('teacherLoginSection').style.display = 'block';
    document.getElementById('teacherDashboardSection').style.display = 'none';
}

async function showTeacherDashboard() {
    document.getElementById('teacherLoginSection').style.display = 'none';
    document.getElementById('teacherDashboardSection').style.display = 'block';

    const userInfo = document.getElementById('userInfo');
    if (currentTeacher) {
        userInfo.textContent = `${currentTeacher.name} (${currentTeacher.student_number}) · 教师`;
    }

    await loadByStudent();
}

async function switchView(view) {
    document.querySelectorAll('.tab').forEach(t => t.classList.toggle('active', t.dataset.view === view));
    document.getElementById('viewByStudent').style.display = view === 'by-student' ? 'block' : 'none';
    document.getElementById('viewByKP').style.display = view === 'by-kp' ? 'block' : 'none';

    if (view === 'by-student') await loadByStudent();
    else await loadByKP();
}

async function loadByStudent() {
    const container = document.getElementById('viewByStudent');
    try {
        const data = await API.get('/api/teacher/ratings/by-student');
        container.innerHTML = data.students.map(s => `
            <div class="student-group">
                <div class="student-header" data-student-id="${s.student.id}">
                    <span>${s.student.name} (${s.student.student_number})</span>
                    <span>▼</span>
                </div>
                <div class="student-ratings" style="display:none;">
                    ${s.ratings.map(r => {
                        const pct = Math.max(0, Math.min(100, ((r.mu - 25) / 150) * 100));
                        let color = pct > 60 ? '#4caf50' : (pct > 35 ? '#ff9800' : '#f44336');
                        return `
                            <div class="mini-rating">
                                <strong>${r.kp_name}:</strong>
                                <span style="color:${color};font-weight:700;">μ=${formatNumber(r.mu)}</span>
                                <span style="color:#999;font-size:0.85em;">σ=${formatNumber(r.sigma)}</span>
                                <span style="color:#aaa;font-size:0.8em;">(${r.questions_answered}题)</span>
                            </div>
                        `;
                    }).join('')}
                    <button class="btn btn-sm btn-outline view-detail-btn" data-student-id="${s.student.id}" style="margin-top:8px;">
                        查看答题历史
                    </button>
                </div>
            </div>
        `).join('');

        // Click to expand student ratings
        container.querySelectorAll('.student-header').forEach(header => {
            header.addEventListener('click', () => {
                const ratings = header.nextElementSibling;
                const arrow = header.querySelector('span:last-child');
                if (ratings.style.display === 'none') {
                    ratings.style.display = 'block';
                    arrow.textContent = '▲';
                } else {
                    ratings.style.display = 'none';
                    arrow.textContent = '▼';
                }
            });
        });

        // View detail buttons
        container.querySelectorAll('.view-detail-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                e.stopPropagation();
                showStudentDetail(btn.dataset.studentId);
            });
        });
    } catch (err) {
        container.innerHTML = '<div class="loading">加载失败: ' + err.message + '</div>';
    }
}

async function loadByKP() {
    const container = document.getElementById('viewByKP');
    try {
        const data = await API.get('/api/teacher/ratings/by-kp');
        container.innerHTML = data.knowledge_points.map(kp => `
            <div class="kp-group">
                <div class="kp-header">📘 ${kp.knowledge_point.name}</div>
                ${kp.students.map(s => {
                    const pct = Math.max(0, Math.min(100, ((s.mu - 25) / 150) * 100));
                    let color = pct > 60 ? '#4caf50' : (pct > 35 ? '#ff9800' : '#f44336');
                    return `
                        <div class="student-row">
                            <span>${s.student_name} (${s.student_number})</span>
                            <span class="mu-badge" style="background:${color};">μ = ${formatNumber(s.mu)}</span>
                        </div>
                    `;
                }).join('')}
            </div>
        `).join('');
    } catch (err) {
        container.innerHTML = '<div class="loading">加载失败: ' + err.message + '</div>';
    }
}

async function showStudentDetail(studentId) {
    try {
        const data = await API.get(`/api/teacher/student/${studentId}/history`);
        const modal = document.getElementById('studentDetailModal');
        document.getElementById('modalTitle').textContent = `${data.student.name} - 答题历史`;

        let html = '';
        if (!data.sessions || data.sessions.length === 0) {
            html = '<p style="text-align:center;color:#999;">暂无答题记录</p>';
        } else {
            data.sessions.forEach((sess, idx) => {
                html += `<h4 style="margin-top:16px;">📝 第${idx+1}次考试 (${sess.started_at})</h4>`;
                html += `<p style="color:#999;font-size:0.85em;">共${sess.total_questions}题，正确${sess.correct_count}题</p>`;
                if (sess.answers) {
                    sess.answers.forEach(a => {
                        const icon = a.is_correct ? '✅' : '❌';
                        html += `
                            <div style="padding:8px;margin:4px 0;background:${a.is_correct ? '#e8f5e9' : '#ffebee'};border-radius:6px;font-size:0.9em;">
                                ${icon} ${a.question_content}<br>
                                <span style="color:#999;">你的答案: ${a.selected_answer} | 正确答案: ${a.correct_answer}</span>
                                ${a.kp_changes ? a.kp_changes.map(kc => {
                                    const diff = kc.mu_after - kc.mu_before;
                                    const arrow = diff > 0 ? '↑' : '↓';
                                    return `<div style="font-size:0.85em;color:${diff>0?'#2e7d32':'#c62828'};">${kc.kp_name}: μ${arrow}${formatNumber(Math.abs(diff))}</div>`;
                                }).join('') : ''}
                            </div>`;
                    });
                }
            });
        }

        document.getElementById('modalBody').innerHTML = html;
        modal.style.display = 'flex';
    } catch (err) {
        showError('加载历史失败: ' + err.message);
    }
}

function closeModal() {
    document.getElementById('studentDetailModal').style.display = 'none';
}
