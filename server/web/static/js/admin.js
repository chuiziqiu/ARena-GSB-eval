// ---- Admin Page Logic ----
let currentAdmin = null;

document.addEventListener('DOMContentLoaded', () => {
    const user = getCurrentUser();
    if (user && user.role === 'admin') {
        currentAdmin = user;
        showAdminPanel();
    }

    document.getElementById('adminLoginForm').addEventListener('submit', handleAdminLogin);
    document.getElementById('logoutAdminBtn').addEventListener('click', adminLogout);

    // Tab switching
    document.querySelectorAll('#adminPanelSection .tab').forEach(tab => {
        tab.addEventListener('click', () => switchAdminPanel(tab.dataset.panel));
    });

    // Buttons
    document.getElementById('addKPBtn').addEventListener('click', () => showKPEditModal());
    document.getElementById('addQuestionBtn').addEventListener('click', () => showQuestionEditModal());
    document.getElementById('addStudentBtn').addEventListener('click', () => showStudentEditModal());

    // Filter
    document.getElementById('filterKP').addEventListener('change', () => loadQuestions());

    // Modal close
    document.querySelector('#editModal .modal-close').addEventListener('click', closeEditModal);
    document.querySelector('#editModal .modal-backdrop').addEventListener('click', closeEditModal);
});

async function handleAdminLogin(e) {
    e.preventDefault();
    const username = document.getElementById('adminLoginNumber').value.trim();
    const password = document.getElementById('adminLoginPassword').value.trim();
    if (!username || !password) return;

    try {
        const data = await API.post('/api/login', { username, password, role: 'admin' });
        currentAdmin = data.student;
        setCurrentUser(currentAdmin);
        showAdminPanel();
    } catch (err) {
        showError(err.message);
    }
}

function adminLogout() {
    clearCurrentUser();
    currentAdmin = null;
    document.getElementById('adminLoginSection').style.display = 'block';
    document.getElementById('adminPanelSection').style.display = 'none';
}

async function showAdminPanel() {
    document.getElementById('adminLoginSection').style.display = 'none';
    document.getElementById('adminPanelSection').style.display = 'block';

    const userInfo = document.getElementById('userInfo');
    if (currentAdmin) {
        userInfo.textContent = `${currentAdmin.name} · 管理员`;
    }

    await loadKPs();
    await loadQuestions();
    await loadStudents();
    await loadKPFilter();
}

function switchAdminPanel(panel) {
    document.querySelectorAll('#adminPanelSection .tab').forEach(t => {
        t.classList.toggle('active', t.dataset.panel === panel);
    });
    document.getElementById('panelKPs').style.display = panel === 'kps' ? 'block' : 'none';
    document.getElementById('panelQuestions').style.display = panel === 'questions' ? 'block' : 'none';
    document.getElementById('panelStudents').style.display = panel === 'students' ? 'block' : 'none';
}

// === Knowledge Points ===
async function loadKPs() {
    try {
        const kps = await API.get('/api/admin/knowledge-points');
        const tbody = document.querySelector('#kpTable tbody');
        tbody.innerHTML = kps.map(kp => `
            <tr>
                <td>${kp.id}</td>
                <td>${kp.name}</td>
                <td>${kp.description || '-'}</td>
                <td>
                    <button class="btn btn-sm btn-outline" onclick="editKP(${kp.id})">编辑</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteKP(${kp.id}, '${kp.name}')">删除</button>
                </td>
            </tr>
        `).join('');
    } catch (err) {
        showError('加载知识点失败: ' + err.message);
    }
}

async function editKP(id) {
    try {
        const kp = await API.get(`/api/admin/knowledge-points/${id}`);
        showKPEditModal(kp);
    } catch (err) {
        showError(err.message);
    }
}

async function deleteKP(id, name) {
    if (!confirm(`确定删除知识点「${name}」？关联的评分数据也将删除。`)) return;
    try {
        await API.del(`/api/admin/knowledge-points/${id}`);
        await loadKPs();
    } catch (err) {
        showError('删除失败: ' + err.message);
    }
}

function showKPEditModal(kp = null) {
    document.getElementById('editModalTitle').textContent = kp ? '编辑知识点' : '新增知识点';
    document.getElementById('editModalBody').innerHTML = `
        <div class="form-group">
            <label>名称</label>
            <input type="text" id="kpName" value="${kp ? kp.name : ''}" required>
        </div>
        <div class="form-group">
            <label>描述</label>
            <textarea id="kpDesc" rows="2">${kp ? kp.description || '' : ''}</textarea>
        </div>
        <button class="btn btn-primary" id="saveKPBtn">保存</button>
    `;
    document.getElementById('editModal').style.display = 'flex';

    document.getElementById('saveKPBtn').addEventListener('click', async () => {
        const name = document.getElementById('kpName').value.trim();
        const description = document.getElementById('kpDesc').value.trim();
        if (!name) return showError('名称不能为空');

        try {
            if (kp) {
                await API.put(`/api/admin/knowledge-points/${kp.id}`, { name, description });
            } else {
                await API.post('/api/admin/knowledge-points', { name, description });
            }
            closeEditModal();
            await loadKPs();
            await loadKPFilter();
        } catch (err) {
            showError('保存失败: ' + err.message);
        }
    });
}

// === Questions ===
async function loadKPFilter() {
    try {
        const kps = await API.get('/api/admin/knowledge-points');
        const select = document.getElementById('filterKP');
        select.innerHTML = '<option value="">全部知识点</option>' +
            kps.map(kp => `<option value="${kp.id}">${kp.name}</option>`).join('');
    } catch (err) { /* ignore */ }
}

async function loadQuestions() {
    const kpID = document.getElementById('filterKP').value;
    try {
        const url = kpID ? `/api/admin/questions?kp_id=${kpID}` : '/api/admin/questions';
        const questions = await API.get(url);
        const tbody = document.querySelector('#questionTable tbody');
        tbody.innerHTML = questions.map(q => `
            <tr>
                <td>${q.id}</td>
                <td style="max-width:250px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" title="${q.content}">${q.content}</td>
                <td>${q.option_a} / ${q.option_b} / ${q.option_c} / ${q.option_d}</td>
                <td><strong>${q.correct_answer}</strong></td>
                <td>${(q.kp_ids || []).join(', ')}</td>
                <td>
                    <button class="btn btn-sm btn-outline" onclick="editQuestion(${q.id})">编辑</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteQuestion(${q.id})">删除</button>
                </td>
            </tr>
        `).join('');
    } catch (err) {
        showError('加载题目失败: ' + err.message);
    }
}

async function editQuestion(id) {
    try {
        const q = await API.get(`/api/admin/questions/${id}`);
        showQuestionEditModal(q);
    } catch (err) {
        showError(err.message);
    }
}

async function deleteQuestion(id) {
    if (!confirm('确定删除这道题目？')) return;
    try {
        await API.del(`/api/admin/questions/${id}`);
        await loadQuestions();
    } catch (err) {
        showError('删除失败: ' + err.message);
    }
}

async function showQuestionEditModal(q = null) {
    const kps = await API.get('/api/admin/knowledge-points');
    const selectedKPIDs = q ? q.kp_ids || [] : [];

    document.getElementById('editModalTitle').textContent = q ? '编辑题目' : '新增题目';
    document.getElementById('editModalBody').innerHTML = `
        <div class="form-group">
            <label>题目内容</label>
            <textarea id="qContent" rows="2" required>${q ? q.content : ''}</textarea>
        </div>
        <div class="form-group">
            <label>选项A</label>
            <input type="text" id="qOptA" value="${q ? q.option_a : ''}" required>
        </div>
        <div class="form-group">
            <label>选项B</label>
            <input type="text" id="qOptB" value="${q ? q.option_b : ''}" required>
        </div>
        <div class="form-group">
            <label>选项C</label>
            <input type="text" id="qOptC" value="${q ? q.option_c : ''}" required>
        </div>
        <div class="form-group">
            <label>选项D</label>
            <input type="text" id="qOptD" value="${q ? q.option_d : ''}" required>
        </div>
        <div class="form-group">
            <label>正确答案</label>
            <select id="qAnswer">
                <option value="A" ${q && q.correct_answer === 'A' ? 'selected' : ''}>A</option>
                <option value="B" ${q && q.correct_answer === 'B' ? 'selected' : ''}>B</option>
                <option value="C" ${q && q.correct_answer === 'C' ? 'selected' : ''}>C</option>
                <option value="D" ${q && q.correct_answer === 'D' ? 'selected' : ''}>D</option>
            </select>
        </div>
        <div class="form-group">
            <label>难度 (默认100)</label>
            <input type="number" id="qDifficulty" value="${q ? q.difficulty : 100.0}" step="0.1" min="25" max="175">
        </div>
        <div class="form-group">
            <label>关联知识点 (3-4个)</label>
            <div style="display:flex;flex-wrap:wrap;gap:8px;">
                ${kps.map(kp => `
                    <label style="font-weight:400;cursor:pointer;">
                        <input type="checkbox" value="${kp.id}" ${selectedKPIDs.includes(kp.id) ? 'checked' : ''}> ${kp.name}
                    </label>
                `).join('')}
            </div>
        </div>
        <button class="btn btn-primary" id="saveQuestionBtn">保存</button>
    `;
    document.getElementById('editModal').style.display = 'flex';

    document.getElementById('saveQuestionBtn').addEventListener('click', async () => {
        const kpIDs = Array.from(document.querySelectorAll('#editModalBody input[type=checkbox]:checked')).map(c => parseInt(c.value));
        if (kpIDs.length < 3 || kpIDs.length > 4) return showError('请选择3-4个知识点');

        const body = {
            content: document.getElementById('qContent').value.trim(),
            option_a: document.getElementById('qOptA').value.trim(),
            option_b: document.getElementById('qOptB').value.trim(),
            option_c: document.getElementById('qOptC').value.trim(),
            option_d: document.getElementById('qOptD').value.trim(),
            correct_answer: document.getElementById('qAnswer').value,
            difficulty: parseFloat(document.getElementById('qDifficulty').value),
            kp_ids: kpIDs,
        };

        try {
            if (q) {
                await API.put(`/api/admin/questions/${q.id}`, body);
            } else {
                await API.post('/api/admin/questions', body);
            }
            closeEditModal();
            await loadQuestions();
        } catch (err) {
            showError('保存失败: ' + err.message);
        }
    });
}

// === Students ===
async function loadStudents() {
    try {
        const students = await API.get('/api/admin/students');
        const tbody = document.querySelector('#studentTable tbody');
        tbody.innerHTML = students.map(s => `
            <tr>
                <td>${s.id}</td>
                <td>${s.name}</td>
                <td>${s.student_number}</td>
                <td>${s.role === 'student' ? '学生' : s.role === 'teacher' ? '教师' : '管理员'}</td>
                <td>
                    <button class="btn btn-sm btn-outline" onclick="editStudent(${s.id})">编辑</button>
                    ${s.role === 'student' ? `<button class="btn btn-sm btn-outline" onclick="resetRatings(${s.id}, '${s.name}')">重置评分</button>` : ''}
                    <button class="btn btn-sm btn-danger" onclick="deleteStudent(${s.id}, '${s.name}')">删除</button>
                </td>
            </tr>
        `).join('');
    } catch (err) {
        showError('加载学生失败: ' + err.message);
    }
}

async function editStudent(id) {
    try {
        const s = await API.get(`/api/admin/students/${id}`);
        showStudentEditModal(s);
    } catch (err) {
        showError(err.message);
    }
}

async function deleteStudent(id, name) {
    if (!confirm(`确定删除学生「${name}」？所有相关数据将被删除。`)) return;
    try {
        await API.del(`/api/admin/students/${id}`);
        await loadStudents();
    } catch (err) {
        showError('删除失败: ' + err.message);
    }
}

function showStudentEditModal(s = null) {
    document.getElementById('editModalTitle').textContent = s ? '编辑学生' : '新增学生';
    document.getElementById('editModalBody').innerHTML = `
        <div class="form-group">
            <label>姓名</label>
            <input type="text" id="sName" value="${s ? s.name : ''}" required>
        </div>
        <div class="form-group">
            <label>学号/工号</label>
            <input type="text" id="sNumber" value="${s ? s.student_number : ''}" required>
        </div>
        <div class="form-group">
            <label>密码 ${s ? '(留空则不修改)' : ''}</label>
            <input type="password" id="sPassword" placeholder="${s ? '留空则不修改' : '请输入密码'}">
        </div>
        <div class="form-group">
            <label>角色</label>
            <select id="sRole">
                <option value="student" ${s && s.role === 'student' ? 'selected' : ''}>学生</option>
                <option value="teacher" ${s && s.role === 'teacher' ? 'selected' : ''}>教师</option>
                <option value="admin" ${s && s.role === 'admin' ? 'selected' : ''}>管理员</option>
            </select>
        </div>
        <button class="btn btn-primary" id="saveStudentBtn">保存</button>
    `;
    document.getElementById('editModal').style.display = 'flex';

    document.getElementById('saveStudentBtn').addEventListener('click', async () => {
        const body = {
            name: document.getElementById('sName').value.trim(),
            student_number: document.getElementById('sNumber').value.trim(),
            password: document.getElementById('sPassword').value,
            role: document.getElementById('sRole').value,
        };
        if (!body.name || !body.student_number || (!s && !body.password)) {
            return showError('请填写所有必填字段');
        }

        try {
            if (s) {
                await API.put(`/api/admin/students/${s.id}`, body);
            } else {
                await API.post('/api/admin/students', body);
            }
            closeEditModal();
            await loadStudents();
        } catch (err) {
            showError('保存失败: ' + err.message);
        }
    });
}

async function resetRatings(id, name) {
    if (!confirm(`确定重置「${name}」的所有知识点评分吗？`)) return;
    try {
        await API.post('/api/admin/reset-ratings', { student_id: id });
        alert('评分已重置');
    } catch (err) {
        showError('重置失败: ' + err.message);
    }
}

function closeEditModal() {
    document.getElementById('editModal').style.display = 'none';
}

// Expose functions to onclick handlers in template
window.editKP = editKP;
window.deleteKP = deleteKP;
window.editQuestion = editQuestion;
window.deleteQuestion = deleteQuestion;
window.editStudent = editStudent;
window.deleteStudent = deleteStudent;
window.resetRatings = resetRatings;
