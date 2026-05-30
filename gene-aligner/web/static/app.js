class GeneAligner {
  constructor() {
    this.apiBase = '/api/v1';
    this.pollIntervals = new Map();
    this.refreshTimer = null;
    this.currentPage = 1;
  }

  async request(endpoint, options = {}) {
    const url = `${this.apiBase}${endpoint}`;
    const config = {
      headers: { 'Accept': 'application/json' },
      ...options,
    };
    if (config.body && !(config.body instanceof FormData)) {
      config.headers['Content-Type'] = 'application/json';
      config.body = JSON.stringify(config.body);
    }
    const response = await fetch(url, config);
    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: response.statusText }));
      throw new Error(error.error || `Request failed: ${response.status}`);
    }
    const contentType = response.headers.get('content-type');
    if (contentType && contentType.includes('application/json')) {
      return response.json();
    }
    return response;
  }

  async uploadFile(file, onProgress) {
    return new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();
      const formData = new FormData();
      formData.append('file', file);

      xhr.upload.addEventListener('progress', (e) => {
        if (e.lengthComputable && onProgress) {
          const percent = Math.round((e.loaded / e.total) * 100);
          onProgress(percent);
        }
      });

      xhr.addEventListener('load', () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          try {
            resolve(JSON.parse(xhr.responseText));
          } catch {
            resolve(xhr.responseText);
          }
        } else {
          try {
            const err = JSON.parse(xhr.responseText);
            reject(new Error(err.error || `Upload failed: ${xhr.status}`));
          } catch {
            reject(new Error(`Upload failed: ${xhr.status}`));
          }
        }
      });

      xhr.addEventListener('error', () => reject(new Error('Network error during upload')));
      xhr.addEventListener('abort', () => reject(new Error('Upload aborted')));

      xhr.open('POST', `${this.apiBase}/tasks/upload`);
      xhr.send(formData);
    });
  }

  async startAlignment(taskId) {
    return this.request(`/tasks/${taskId}/align`, { method: 'POST' });
  }

  async generateHeatmap(taskId) {
    return this.request(`/tasks/${taskId}/heatmap/generate`, { method: 'POST' });
  }

  async pollTaskStatus(taskId) {
    if (this.pollIntervals.has(taskId)) return;

    return new Promise((resolve, reject) => {
      const poll = async () => {
        try {
          const task = await this.getTask(taskId);
          this.onTaskUpdate(task);

          if (task.status === 'completed' || task.status === 'failed') {
            this.stopPolling(taskId);
            resolve(task);
          }
        } catch (err) {
          this.stopPolling(taskId);
          reject(err);
        }
      };

      poll();
      const intervalId = setInterval(poll, 2000);
      this.pollIntervals.set(taskId, intervalId);
    });
  }

  stopPolling(taskId) {
    const intervalId = this.pollIntervals.get(taskId);
    if (intervalId) {
      clearInterval(intervalId);
      this.pollIntervals.delete(taskId);
    }
  }

  onTaskUpdate(task) {
    const el = document.querySelector(`[data-task-id="${task.id}"] .task-progress-fill`);
    if (el) {
      el.className = `task-progress-fill ${task.status}`;
    }
    const statusEl = document.querySelector(`[data-task-id="${task.id}"] .task-status`);
    if (statusEl) {
      statusEl.className = `task-status ${task.status}`;
      statusEl.textContent = task.status;
    }
  }

  async getTask(taskId) {
    return this.request(`/tasks/${taskId}`);
  }

  async loadTasks(page = 1) {
    return this.request(`/tasks?page=${page}&page_size=20`);
  }

  async getSimilarityMatrix(taskId) {
    return this.request(`/tasks/${taskId}/matrix`);
  }

  async loadWorkers() {
    return this.request('/workers');
  }

  downloadFile(url, filename) {
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
  }

  downloadResults(taskId, type = 'results') {
    const url = `${this.apiBase}/tasks/${taskId}/download/${type}`;
    this.downloadFile(url, `${taskId}_${type}.csv`);
  }

  downloadExcel(taskId, type = 'results') {
    const url = `${this.apiBase}/tasks/${taskId}/download/${type}/excel`;
    this.downloadFile(url, `${taskId}_${type}.xlsx`);
  }

  renderSimilarityMatrix(data) {
    if (!data || !data.matrix) {
      return '<p class="empty-state">No similarity data available yet.</p>';
    }

    const matrix = data.matrix;
    const n = matrix.length;
    const labels = [];
    for (let i = 0; i < n; i++) {
      labels.push(`Seq ${i + 1}`);
    }

    let html = '<div class="similarity-matrix-wrapper"><table class="similarity-matrix"><thead><tr><th></th>';

    labels.forEach((label) => {
      html += `<th>${this.escapeHtml(label)}</th>`;
    });
    html += '</tr></thead><tbody>';

    matrix.forEach((row, i) => {
      html += `<tr><th class="row-header">${this.escapeHtml(labels[i])}</th>`;
      row.forEach((val) => {
        const bgColor = this.similarityColor(val);
        html += `<td style="background:${bgColor};color:${val > 0.6 ? '#fff' : '#ccc'}" title="Similarity: ${val.toFixed(4)}">${val.toFixed(2)}</td>`;
      });
      html += '</tr>';
    });

    html += '</tbody></table></div>';
    return html;
  }

  similarityColor(value) {
    const clamped = Math.max(0, Math.min(1, value));
    if (clamped < 0.5) {
      const t = clamped / 0.5;
      const r = Math.round(26 + t * (233 - 26));
      const g = Math.round(26 + t * (69 - 26));
      const b = Math.round(46 + t * (96 - 46));
      return `rgb(${r},${g},${b})`;
    }
    const t = (clamped - 0.5) / 0.5;
    const r = Math.round(233 + t * (46 - 233));
    const g = Math.round(69 + t * (204 - 69));
    const b = Math.round(96 + t * (113 - 96));
    return `rgb(${r},${g},${b})`;
  }

  renderResults(results) {
    if (!results || results.length === 0) {
      return '<p class="empty-state">No alignment results available yet.</p>';
    }

    const columns = ['seq_a_name', 'seq_b_name', 'score', 'identity', 'similarity', 'gap_openings'];
    const headers = ['Seq A', 'Seq B', 'Score', 'Identity %', 'Similarity %', 'Gap Opens'];

    let html = '<table class="data-table"><thead><tr>';
    headers.forEach((h) => {
      html += `<th>${h}</th>`;
    });
    html += '</tr></thead><tbody>';

    results.forEach((row) => {
      html += '<tr>';
      columns.forEach((key) => {
        const val = row[key];
        const cellClass = key.includes('name') ? 'sequence-id' : key.includes('score') || key.includes('identity') || key.includes('similarity') ? 'score-cell' : '';
        const display = typeof val === 'number' ? val.toFixed(2) : this.escapeHtml(String(val || ''));
        html += `<td class="${cellClass}">${display}</td>`;
      });
      html += '</tr>';
    });

    html += '</tbody></table>';
    return html;
  }

  renderHeatmapImage(taskId) {
    const heatmapUrl = `${this.apiBase}/tasks/${taskId}/heatmap`;
    return `
      <div class="heatmap-container">
        <img id="heatmap-img-${taskId}" 
             src="${heatmapUrl}" 
             alt="Similarity Heatmap" 
             class="heatmap-image"
             onerror="this.style.display='none'; this.parentNode.innerHTML='<div class=\\'heatmap-placeholder\\'><p>Heatmap not yet generated.</p><button class=\\'btn btn-primary btn-sm\\' onclick=\\'app.generateAndShowHeatmap(\"${taskId}\")\\'>Generate Heatmap</button></div>'"
        />
      </div>`;
  }

  async generateAndShowHeatmap(taskId) {
    const container = document.querySelector(`[data-task-id="${taskId}"] .heatmap-container`);
    if (container) {
      container.innerHTML = '<div class="heatmap-placeholder"><span class="spinner"></span> Generating heatmap...</div>';
    }

    try {
      await this.generateHeatmap(taskId);
      const imgHtml = this.renderHeatmapImage(taskId);
      const wrapper = document.querySelector(`[data-task-id="${taskId}"] .heatmap-container`);
      if (wrapper) {
        wrapper.outerHTML = imgHtml;
      }
      this.showToast('Heatmap generated successfully!', 'success');
    } catch (err) {
      const wrapper = document.querySelector(`[data-task-id="${taskId}"] .heatmap-container`);
      if (wrapper) {
        wrapper.innerHTML = `<div class="heatmap-placeholder"><p>Failed: ${this.escapeHtml(err.message)}</p><button class="btn btn-secondary btn-sm" onclick="app.generateAndShowHeatmap('${taskId}')">Retry</button></div>`;
      }
    }
  }

  renderTaskList(tasks) {
    if (!tasks || tasks.length === 0) {
      return '<div class="empty-state"><div class="empty-icon">&#x1F9EC;</div><p>No tasks yet. Upload a FASTA file to get started.</p></div>';
    }

    return tasks.map((task) => this.renderTaskItem(task)).join('');
  }

  renderTaskItem(task) {
    const created = task.created_at ? new Date(task.created_at).toLocaleString() : '';
    return `
      <div class="task-item" data-task-id="${task.id}">
        <div class="task-summary" onclick="app.toggleTaskDetail('${task.id}')">
          <div class="task-info">
            <span class="task-id">${this.escapeHtml(task.id.substring(0, 8))}</span>
            <span class="task-name">${task.sequence_count || 0} sequences</span>
          </div>
          <div class="task-meta">
            <span class="task-status ${task.status}">${task.status}</span>
            <div class="task-progress-bar">
              <div class="task-progress-fill ${task.status}"></div>
            </div>
            <span class="task-time">${created}</span>
            <span class="task-expand-icon">&#x25BC;</span>
          </div>
        </div>
        <div class="task-detail" id="detail-${task.id}">
          <div class="loading-overlay" id="detail-loading-${task.id}">
            <span class="spinner"></span> Loading details...
          </div>
        </div>
      </div>`;
  }

  async loadTaskDetail(taskId) {
    const detailEl = document.getElementById(`detail-${taskId}`);
    if (!detailEl) return;

    try {
      const task = await this.getTask(taskId);

      let html = '';

      if (task.sequences && task.sequences.length > 0) {
        html += '<div class="detail-section"><h4>Sequences</h4><div class="sequence-list">';
        task.sequences.forEach((seq) => {
          html += `<span class="sequence-tag">${this.escapeHtml(seq.name)} (${seq.length}bp)</span>`;
        });
        html += '</div></div>';
      }

      if (task.status === 'completed') {
        html += '<div class="detail-section"><h4>&#x1F4CA; Similarity Heatmap</h4>';
        html += this.renderHeatmapImage(taskId);
        html += '</div>';

        try {
          const matrixData = await this.getSimilarityMatrix(taskId);
          if (matrixData) {
            html += '<div class="detail-section"><h4>&#x1F4CB; Similarity Matrix</h4>';
            html += this.renderSimilarityMatrix(matrixData);
            html += '</div>';
          }
        } catch (e) {
        }

        if (task.results && task.results.length > 0) {
          html += '<div class="detail-section"><h4>&#x1F50D; Alignment Results</h4>';
          html += this.renderResults(task.results);
          html += '</div>';
        }

        html += '<div class="detail-section"><h4>&#x1F4E5; Download</h4>';
        html += '<div class="download-actions">';

        html += '<div class="download-group">';
        html += '<span class="download-label">Results:</span>';
        html += `<button class="btn btn-secondary btn-sm" onclick="app.downloadResults('${taskId}', 'results')">&#x1F4C4; CSV</button>`;
        html += `<button class="btn btn-secondary btn-sm" onclick="app.downloadExcel('${taskId}', 'results')">&#x1F4CA; Excel</button>`;
        html += '</div>';

        html += '<div class="download-group">';
        html += '<span class="download-label">Matrix:</span>';
        html += `<button class="btn btn-secondary btn-sm" onclick="app.downloadResults('${taskId}', 'matrix')">&#x1F4C4; CSV</button>`;
        html += `<button class="btn btn-secondary btn-sm" onclick="app.downloadExcel('${taskId}', 'matrix')">&#x1F4CA; Excel</button>`;
        html += '</div>';

        html += '</div></div>';
      } else if (task.status === 'pending') {
        html += '<div class="download-actions">';
        html += `<button class="btn btn-primary btn-sm" onclick="app.startAndPoll('${taskId}')">&#x25B6; Start Alignment</button>`;
        html += '</div>';
      } else if (task.status === 'running') {
        html += '<div class="detail-section"><p style="color:var(--info)">&#x23F3; Alignment in progress...</p></div>';
      }

      detailEl.innerHTML = html;
    } catch (err) {
      detailEl.innerHTML = `<p style="color:var(--error)">Failed to load details: ${this.escapeHtml(err.message)}</p>`;
    }
  }

  async toggleTaskDetail(taskId) {
    const taskEl = document.querySelector(`[data-task-id="${taskId}"]`);
    if (!taskEl) return;

    const wasExpanded = taskEl.classList.contains('expanded');
    taskEl.classList.toggle('expanded');

    if (!wasExpanded) {
      const detailEl = document.getElementById(`detail-${taskId}`);
      if (detailEl && detailEl.querySelector('.loading-overlay')) {
        await this.loadTaskDetail(taskId);
      }
    }
  }

  async startAndPoll(taskId) {
    try {
      await this.startAlignment(taskId);
      this.showToast('Alignment started', 'success');
      this.pollTaskStatus(taskId).then(() => {
        this.loadTaskDetail(taskId);
      });
    } catch (err) {
      this.showToast(`Failed to start alignment: ${err.message}`, 'error');
    }
  }

  renderWorkers(data) {
    const workers = (data && data.workers) || [];
    if (workers.length === 0) {
      return '<div class="empty-state"><div class="empty-icon">&#x1F5A5;&#xFE0F;</div><p>No worker nodes registered.</p></div>';
    }

    return `<div class="worker-grid">${workers.map((w) => `
      <div class="worker-card">
        <div class="worker-header">
          <span class="worker-name">${this.escapeHtml(w.id ? w.id.substring(0, 8) : 'Worker')}</span>
          <span class="worker-status ${w.status === 'offline' ? 'inactive' : ''}"></span>
        </div>
        <div class="worker-detail">
          ${w.host_name ? `<div>Host: ${this.escapeHtml(w.host_name)}</div>` : ''}
          ${w.ip_address ? `<div>IP: ${this.escapeHtml(w.ip_address)}:${w.port}</div>` : ''}
          <div>Status: ${this.escapeHtml(w.status || 'unknown')}</div>
          ${w.last_heartbeat ? `<div>Last heartbeat: ${new Date(w.last_heartbeat).toLocaleTimeString()}</div>` : ''}
          ${w.task_count !== undefined ? `<div>Tasks completed: ${w.task_count}</div>` : ''}
        </div>
      </div>`).join('')}</div>`;
  }

  showToast(message, type = 'info') {
    const container = document.getElementById('toast-container');
    if (!container) return;

    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    const icons = { success: '\u2713', error: '\u2717', warning: '\u26A0', info: '\u2139' };
    toast.innerHTML = `<span>${icons[type] || '\u2139'}</span> ${this.escapeHtml(message)}`;
    container.appendChild(toast);

    setTimeout(() => {
      if (toast.parentNode) toast.parentNode.removeChild(toast);
    }, 4000);
  }

  escapeHtml(str) {
    const div = document.createElement('div');
    div.textContent = str;
    return div.innerHTML;
  }

  async refreshTasks() {
    const container = document.getElementById('task-list');
    if (!container) return;

    try {
      const data = await this.loadTasks(this.currentPage);
      const tasks = data.tasks || [];
      const total = data.total || 0;

      container.innerHTML = this.renderTaskList(tasks);

      const pageInfo = document.getElementById('page-info');
      if (pageInfo) {
        const totalPages = Math.ceil(total / 20);
        pageInfo.textContent = `Page ${this.currentPage} of ${totalPages || 1}`;
      }

      tasks.filter((t) => t.status === 'running').forEach((t) => {
        this.pollTaskStatus(t.id).then(() => {
          this.refreshTasks();
        });
      });
    } catch (err) {
      container.innerHTML = `<p style="color:var(--error)">Failed to load tasks: ${this.escapeHtml(err.message)}</p>`;
    }
  }

  async refreshWorkers() {
    const container = document.getElementById('worker-list');
    if (!container) return;

    try {
      const data = await this.loadWorkers();
      container.innerHTML = this.renderWorkers(data);
    } catch (err) {
      container.innerHTML = `<p style="color:var(--error)">Failed to load workers: ${this.escapeHtml(err.message)}</p>`;
    }
  }

  prevPage() {
    if (this.currentPage > 1) {
      this.currentPage--;
      this.refreshTasks();
    }
  }

  nextPage() {
    this.currentPage++;
    this.refreshTasks();
  }

  startAutoRefresh(intervalMs = 10000) {
    this.stopAutoRefresh();
    this.refreshTimer = setInterval(() => {
      this.refreshTasks();
      this.refreshWorkers();
    }, intervalMs);
  }

  stopAutoRefresh() {
    if (this.refreshTimer) {
      clearInterval(this.refreshTimer);
      this.refreshTimer = null;
    }
  }
}

let app;

document.addEventListener('DOMContentLoaded', () => {
  app = new GeneAligner();

  const uploadZone = document.getElementById('upload-zone');
  const fileInput = document.getElementById('file-input');
  const uploadForm = document.getElementById('upload-form');
  const progressContainer = document.getElementById('upload-progress');
  const progressFill = document.getElementById('upload-progress-fill');
  const progressLabel = document.getElementById('upload-progress-label');

  if (uploadZone && fileInput) {
    uploadZone.addEventListener('click', () => fileInput.click());

    uploadZone.addEventListener('dragover', (e) => {
      e.preventDefault();
      uploadZone.classList.add('drag-over');
    });

    uploadZone.addEventListener('dragleave', (e) => {
      e.preventDefault();
      uploadZone.classList.remove('drag-over');
    });

    uploadZone.addEventListener('drop', (e) => {
      e.preventDefault();
      uploadZone.classList.remove('drag-over');
      const files = e.dataTransfer.files;
      if (files.length > 0) {
        fileInput.files = files;
        handleFileSelect(files[0]);
      }
    });

    fileInput.addEventListener('change', () => {
      if (fileInput.files.length > 0) {
        handleFileSelect(fileInput.files[0]);
      }
    });
  }

  async function handleFileSelect(file) {
    const validExts = ['.fasta', '.fa', '.fna', '.fas', '.txt'];
    const ext = '.' + file.name.split('.').pop().toLowerCase();
    if (!validExts.includes(ext)) {
      app.showToast('Please upload a FASTA file (.fasta, .fa, .fna)', 'warning');
      return;
    }

    const uploadBtn = document.getElementById('upload-btn');
    if (uploadBtn) uploadBtn.disabled = true;

    if (progressContainer) progressContainer.classList.add('active');
    if (progressFill) progressFill.style.width = '0%';
    if (progressLabel) progressLabel.textContent = '0%';

    try {
      const result = await app.uploadFile(file, (percent) => {
        if (progressFill) progressFill.style.width = `${percent}%`;
        if (progressLabel) progressLabel.textContent = `${percent}%`;
      });

      app.showToast(`File uploaded! Task ID: ${result.id ? result.id.substring(0, 8) : 'unknown'}`, 'success');
      app.refreshTasks();

      const taskId = result.id;
      if (taskId && result.status === 'pending') {
        await app.startAndPoll(taskId);
      }
    } catch (err) {
      app.showToast(`Upload failed: ${err.message}`, 'error');
    } finally {
      if (uploadBtn) uploadBtn.disabled = false;
      setTimeout(() => {
        if (progressContainer) progressContainer.classList.remove('active');
        if (progressFill) progressFill.style.width = '0%';
      }, 1500);
    }
  }

  if (uploadForm) {
    uploadForm.addEventListener('submit', (e) => {
      e.preventDefault();
      if (fileInput && fileInput.files.length > 0) {
        handleFileSelect(fileInput.files[0]);
      } else {
        app.showToast('Please select a file first', 'warning');
      }
    });
  }

  app.refreshTasks();
  app.refreshWorkers();
  app.startAutoRefresh(10000);
});
