// SoloProxy frontend controller (zero-dependency native JS for Wails v2)
const api = () => window.go && window.go.main && window.go.main.App;

let state = {
  os: 'windows',
  config: { proxyUrl: 'http://127.0.0.1:10808', noProxy: '', verifyPortOwner: true, allowedOwners: [] },
  proxyHealth: null,
  scannedApps: [],
  managedList: []
};

function showToast(msg, isErr = false) {
  const el = document.getElementById('toast');
  el.classList.toggle('err', isErr);
  document.getElementById('toastText').textContent = msg;
  el.classList.add('show');
}

function hideToast() {
  document.getElementById('toast').classList.remove('show');
}

function switchTab(tab, btn) {
  document.querySelectorAll('.view').forEach(v => v.classList.remove('active'));
  document.getElementById('view-' + tab).classList.add('active');
  document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
  if (btn) btn.classList.add('active');
}

function escapeHtml(str) {
  return String(str || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

async function refreshDashboard(notify = false) {
  if (!api()) {
    showToast('当前处于纯浏览器预览模式，请通过 SoloProxy 客户端运行。', true);
    return;
  }
  try {
    state = await api().GetDashboard();
    renderAll();
    if (notify) showToast('本机软件与代理状态已刷新');
  } catch (err) {
    showToast('加载失败：' + err, true);
  }
}

function renderAll() {
  document.getElementById('osTag').textContent = state.os === 'darwin' ? 'macOS' : 'Windows';
  document.getElementById('entryCountBadge').textContent = (state.managedList || []).length;
  document.getElementById('configDirHint').textContent = state.configBaseDir ? `配置目录: ${state.configBaseDir}` : '';

  // Sidebar proxy pill
  const h = state.proxyHealth || {};
  const dot = document.getElementById('proxyDot');
  dot.className = 'dot ' + (h.tcpReach ? 'ok' : 'err');
  document.getElementById('proxyStatusLabel').textContent = h.tcpReach ? '本地代理在线' : '代理未连通';
  document.getElementById('sidebarProxyUrl').textContent = state.config.proxyUrl || '';
  document.getElementById('sidebarExitInfo').textContent = h.exitIp
    ? `出口: ${h.exitIp} (${h.exitRegion || 'OK'})`
    : (h.error || '点击代理页测通');

  // Config inputs
  document.getElementById('gProxy').value = state.config.proxyUrl || '';
  document.getElementById('fProxy').value = state.config.proxyUrl || '';
  document.getElementById('gNoProxy').value = state.config.noProxy || '';
  document.getElementById('gOwners').value = (state.config.allowedOwners || []).join(', ');
  document.getElementById('gVerifyOwner').checked = !!state.config.verifyPortOwner;

  // Exit badge
  const exitBadge = document.getElementById('exitIpBadge');
  if (h.exitIp) {
    exitBadge.className = 'tag ok';
    exitBadge.textContent = `出口 IP：${h.exitIp} (${h.exitRegion || ''})`;
  } else {
    exitBadge.className = 'tag warn';
    exitBadge.textContent = h.tcpReach ? '端口在线 · 未获取到出口信息' : '本地代理离线';
  }

  // Scan grid
  const scanned = state.scannedApps || [];
  const detectedCount = scanned.filter(s => s.detected).length;
  document.getElementById('scanSummary').textContent = `已自动检测到 ${detectedCount} / ${scanned.length} 款预置软件`;
  document.getElementById('scanGrid').innerHTML = scanned.map(s => {
    const p = s.preset;
    let badge = '<span class="tag">未检测到</span>';
    let action = `<button class="btn btn-sm" onclick="prefillManual('${p.id}')">手动指定</button>`;
    if (s.alreadyLinked) {
      badge = '<span class="tag ok">已建入口</span>';
      action = `<button class="btn btn-sm" onclick="launchEntry('${escapeHtml(s.linkedEntryId)}')">立即启动</button>`;
    } else if (s.detected) {
      badge = '<span class="tag warn">已检测到</span>';
      action = `<button class="btn btn-sm btn-primary" onclick="createFromPreset('${p.id}')">一键创建</button>`;
    }
    return `
      <div class="scan-card">
        <div class="scan-info">
          <div class="app-icon" style="background:${escapeHtml(p.color)}">${escapeHtml(p.abbr)}</div>
          <div style="min-width:0;">
            <div class="scan-name">${escapeHtml(p.name)} ${badge}</div>
            <div class="scan-path" title="${escapeHtml(s.detectedPath || p.description)}">${escapeHtml(s.detectedPath || p.description)}</div>
          </div>
        </div>
        ${action}
      </div>
    `;
  }).join('');

  // Managed entries
  const list = state.managedList || [];
  const listEl = document.getElementById('entryList');
  if (!list.length) {
    listEl.innerHTML = '<div class="form-card" style="text-align:center;color:var(--text-sub);padding:26px;">当前还没有通过 SoloProxy 创建的代理入口，可直接在上方扫描结果点「一键创建」，或去「+ 手动添加软件」。</div>';
    return;
  }

  listEl.innerHTML = list.map(e => `
    <div class="entry-card">
      <div class="entry-top">
        <div class="entry-info">
          <div class="app-icon" style="background:${escapeHtml(e.color || '#475569')}">${escapeHtml(e.abbr || 'APP')}</div>
          <div style="min-width:0;">
            <div class="entry-name">
              <span>${escapeHtml(e.name)}</span>
              ${e.presetId ? '<span class="tag preset">预置</span>' : '<span class="tag">自定义</span>'}
              ${e.syncCursorSettings ? '<span class="tag">三通道 + settings.json</span>' : '<span class="tag">双通道</span>'}
            </div>
            <div class="entry-path">${escapeHtml(e.targetPath)}</div>
          </div>
        </div>
        <div class="entry-actions">
          <button class="btn btn-sm" onclick="testEntryUrls('${escapeHtml(e.id)}')">测通官方地址</button>
          <button class="btn btn-sm" onclick="launchEntry('${escapeHtml(e.id)}')">启动</button>
          <button class="btn btn-sm btn-danger" onclick="removeEntry('${escapeHtml(e.id)}', ${e.syncCursorSettings ? 'true' : 'false'})">移除入口</button>
        </div>
      </div>
      <div class="entry-foot">
        <span>桌面快捷方式：<span class="mono">${escapeHtml(e.shortcutPath)}</span></span>
        <span>代理：<span class="mono">${escapeHtml(e.proxyUrl)}</span></span>
      </div>
    </div>
  `).join('');
}

async function createFromPreset(presetId) {
  try {
    const entry = await api().CreateFromPreset(presetId);
    showToast(`已成功创建桌面代理入口「${entry.name}」`);
    await refreshDashboard(false);
  } catch (err) {
    showToast('创建失败：' + err, true);
  }
}

async function createAllDetected() {
  const targets = (state.scannedApps || []).filter(s => s.detected && !s.alreadyLinked);
  if (!targets.length) {
    showToast('当前所有已检测到的预置软件都已创建入口');
    return;
  }
  let ok = 0;
  for (const s of targets) {
    try {
      await api().CreateFromPreset(s.preset.id);
      ok++;
    } catch (_) {}
  }
  showToast(`已一键创建 ${ok} 个桌面代理入口`);
  await refreshDashboard(false);
}

function prefillManual(presetId) {
  const item = (state.scannedApps || []).find(s => s.preset.id === presetId);
  if (item) {
    const p = item.preset;
    document.getElementById('fName').value = p.defaultShortcut;
    document.getElementById('fTestUrls').value = (p.testUrls || []).join(', ');
    document.getElementById('cCli').checked = p.useCliArgs;
    document.getElementById('cEnv').checked = p.useEnvVars;
    document.getElementById('cKill').checked = p.killExisting;
    document.getElementById('cSettings').checked = p.syncCursorSettings;
  }
  switchTab('create', document.querySelector('[data-tab="create"]'));
}

async function pickBinary() {
  try {
    const res = await api().PickAppBinary();
    if (res && res.path) {
      document.getElementById('fExe').value = res.path;
      if (!document.getElementById('fName').value.trim()) {
        document.getElementById('fName').value = res.defaultName;
      }
    }
  } catch (err) {
    showToast('选择程序失败：' + err, true);
  }
}

async function openProcessPicker() {
  const box = document.getElementById('procPickerBox');
  const list = document.getElementById('procList');
  box.style.display = 'block';
  list.innerHTML = '<div style="color:var(--text-sub);font-size:12px;">正在读取运行中进程...</div>';
  try {
    const procs = await api().ListRunningProcesses();
    if (!procs || !procs.length) {
      list.innerHTML = '<div style="color:var(--text-sub);font-size:12px;">未发现可选窗口进程</div>';
      return;
    }
    list.innerHTML = procs.map(p => `
      <button class="proc-item" onclick="selectProcess('${escapeHtml(p.path).replace(/\\/g, '\\\\')}', '${escapeHtml(p.name)}')">
        <strong>${escapeHtml(p.name)}</strong> <span class="mono" style="color:var(--text-sub);font-size:11px;">${escapeHtml(p.path)}</span>
      </button>
    `).join('');
  } catch (err) {
    list.innerHTML = `<div style="color:var(--danger);font-size:12px;">读取失败: ${escapeHtml(err)}</div>`;
  }
}

function selectProcess(path, name) {
  document.getElementById('fExe').value = path;
  document.getElementById('fName').value = `${name}（走代理）`;
  document.getElementById('procPickerBox').style.display = 'none';
}

async function submitCustomEntry() {
  const targetPath = document.getElementById('fExe').value.trim();
  const name = document.getElementById('fName').value.trim();
  const proxyUrl = document.getElementById('fProxy').value.trim();
  const rawUrls = document.getElementById('fTestUrls').value.split(',').map(s => s.trim()).filter(Boolean);
  if (!targetPath) {
    showToast('请先选择目标软件主启动进程', true);
    return;
  }
  try {
    const entry = await api().CreateEntry({
      presetId: '',
      name,
      targetPath,
      proxyUrl,
      useCliArgs: document.getElementById('cCli').checked,
      useEnvVars: document.getElementById('cEnv').checked,
      killExisting: document.getElementById('cKill').checked,
      syncCursorSettings: document.getElementById('cSettings').checked,
      extraElectronEnv: false,
      testUrls: rawUrls
    });
    showToast(`已创建桌面代理入口「${entry.name}」`);
    document.getElementById('fExe').value = '';
    document.getElementById('fName').value = '';
    switchTab('manage', document.querySelector('[data-tab="manage"]'));
    await refreshDashboard(false);
  } catch (err) {
    showToast('创建失败：' + err, true);
  }
}

async function removeEntry(id, hasSettings) {
  try {
    await api().RemoveEntry(id, !!hasSettings);
    showToast('已移除该代理启动入口（原软件与系统代理不受影响）');
    await refreshDashboard(false);
  } catch (err) {
    showToast('移除失败：' + err, true);
  }
}

async function launchEntry(id) {
  try {
    await api().LaunchEntry(id);
    showToast('已触发代理启动入口');
  } catch (err) {
    showToast('启动失败：' + err, true);
  }
}

async function testEntryUrls(id) {
  const entry = (state.managedList || []).find(e => e.id === id);
  if (!entry || !entry.testUrls || !entry.testUrls.length) {
    showToast('该入口未配置官方测试地址', true);
    return;
  }
  showToast(`正在经由 ${entry.proxyUrl} 测试 ${entry.name} 的官方地址...`);
  try {
    const res = await api().TestURLs(entry.proxyUrl, entry.testUrls);
    const summary = res.map(r => `${r.url} => ${r.ok ? `OK (${r.statusCode}, ${r.latencyMs}ms)` : `失败 (${r.error})`}`).join(' | ');
    showToast(summary, !res.every(r => r.ok));
  } catch (err) {
    showToast('测试失败：' + err, true);
  }
}

async function testCustomUrls() {
  const proxyUrl = document.getElementById('fProxy').value.trim();
  const urls = document.getElementById('fTestUrls').value.split(',').map(s => s.trim()).filter(Boolean);
  if (!urls.length) {
    showToast('请先填写至少一个官方测试地址', true);
    return;
  }
  const out = document.getElementById('customTestOut');
  out.textContent = '正在经由代理探测...';
  try {
    const res = await api().TestURLs(proxyUrl, urls);
    out.innerHTML = res.map(r =>
      `<div><span class="mono">${escapeHtml(r.url)}</span> → <strong>${r.ok ? `调通 (HTTP ${r.statusCode} · ${r.latencyMs}ms)` : `失败 (${escapeHtml(r.error)})`}</strong></div>`
    ).join('');
  } catch (err) {
    out.textContent = '测试出错: ' + err;
  }
}

async function autoDetectProxy() {
  try {
    const detected = await api().DetectProxy();
    document.getElementById('gProxy').value = detected;
    showToast('探测到可用本地代理地址：' + detected);
  } catch (err) {
    showToast('探测失败：' + err, true);
  }
}

async function saveGlobalConfig() {
  const owners = document.getElementById('gOwners').value.split(',').map(s => s.trim()).filter(Boolean);
  const cfg = {
    proxyUrl: document.getElementById('gProxy').value.trim(),
    noProxy: document.getElementById('gNoProxy').value.trim(),
    verifyPortOwner: document.getElementById('gVerifyOwner').checked,
    allowedOwners: owners
  };
  try {
    await api().SaveConfig(cfg);
    showToast('全局代理配置已保存，并已同步更新所有托管入口');
    await refreshDashboard(false);
  } catch (err) {
    showToast('保存失败：' + err, true);
  }
}

async function runAllPresetTests() {
  const proxyUrl = document.getElementById('gProxy').value.trim();
  const tbody = document.getElementById('presetTestBody');
  tbody.innerHTML = '<tr><td colspan="4" class="empty-cell">正在经由 ' + escapeHtml(proxyUrl) + ' 并发探测 4 款预置工具的官方地址...</td></tr>';
  try {
    const [health, results] = await Promise.all([
      api().TestProxyHealth(proxyUrl),
      api().TestAllPresets(proxyUrl)
    ]);
    state.proxyHealth = health;
    renderAll();

    tbody.innerHTML = results.map(item => `
      <tr>
        <td><strong>${escapeHtml(item.name)}</strong></td>
        <td class="mono">${item.results.map(r => escapeHtml(r.url)).join('<br>')}</td>
        <td>${escapeHtml(item.expectedHint)}</td>
        <td>${item.results.map(r => r.ok
          ? `<span class="tag ok">● 调通 (${r.statusCode} · ${r.latencyMs}ms)</span>`
          : `<span class="tag warn">✕ 失败 (${escapeHtml(r.error || '超时')})</span>`
        ).join('<br>')}</td>
      </tr>
    `).join('');
    showToast('预置 4 款工具官方地址体检完成');
  } catch (err) {
    tbody.innerHTML = `<tr><td colspan="4" class="empty-cell">检测失败: ${escapeHtml(err)}</td></tr>`;
  }
}

window.addEventListener('DOMContentLoaded', () => {
  refreshDashboard(false);
});
