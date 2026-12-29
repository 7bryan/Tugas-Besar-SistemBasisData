const $ = s => document.querySelector(s);
const fmtRp = n => 'Rp ' + Number(n || 0).toLocaleString('id-ID');

const MENUS = {
  pegawai: [
    { id: 'dashboard', label: 'Dashboard', icon: 'bi-speedometer2' },
    { id: 'kendaraan', label: 'Kendaraan', icon: 'bi-car-front' },
    { id: 'pelanggan', label: 'Pelanggan', icon: 'bi-people' },
    { id: 'rental', label: 'Transaksi Rental', icon: 'bi-receipt' },
    { id: 'pembayaran', label: 'Pembayaran', icon: 'bi-wallet2' },
  ],
  pelanggan: [
    { id: 'katalog', label: 'Katalog Kendaraan', icon: 'bi-grid' },
    { id: 'riwayat', label: 'Riwayat Rental', icon: 'bi-clock-history' },
  ]
};

function guard(fn) {
  return async (...args) => {
    try {
      await fn(...args);
    } catch (err) {
      alert(err.message || 'Terjadi kesalahan');
    }
  };
}

function getCurrentRoute(role) {
  const hash = location.hash.replace('#', '');
  const list = MENUS[role] || MENUS.pegawai;
  return list.some(m => m.id === hash) ? hash : list[0].id;
}

function renderMenu(role, activeRoute) {
  const items = MENUS[role] || MENUS.pegawai;
  $('#menu').innerHTML = items.map(m => `
    <a href="#${m.id}" class="${m.id === activeRoute ? 'active' : ''}">
      <i class="bi ${m.icon}"></i>
      <span>${m.label}</span>
    </a>
  `).join('');
}

function openModal(title, bodyHtml, onSubmit) {
  $('#mTitle').textContent = title;
  $('#mBody').innerHTML = bodyHtml;
  const modalEl = $('#modal');
  const modal = bootstrap.Modal.getOrCreateInstance(modalEl);
  $('#modalForm').onsubmit = guard(async e => {
    e.preventDefault();
    const data = Object.fromEntries(new FormData(e.target));
    await onSubmit(data);
    modal.hide();
    await render();
  });
  modal.show();
}

function statusBadge(status) {
  const s = (status || '').toLowerCase();
  if (s === 'tersedia' || s === 'lunas' || s === 'selesai') return `<span class="badge bg-success-subtle text-success">${status}</span>`;
  if (s === 'disewa' || s === 'berjalan' || s === 'pending') return `<span class="badge bg-warning-subtle text-warning-emphasis">${status}</span>`;
  return `<span class="badge bg-secondary-subtle text-secondary">${status || '-'}</span>`;
}

async function viewDashboard() {
  const [kendaraan, rental, pembayaran] = await Promise.all([
    api('GET', '/kendaraan').catch(() => ({ data: [] })),
    api('GET', '/rental').catch(() => ({ data: [] })),
    api('GET', '/pembayaran').catch(() => ({ data: [] })),
  ]);
  const vList = kendaraan.data || [];
  const rList = rental.data || [];
  const pList = pembayaran.data || [];
  const tersedia = vList.filter(v => (v.status || '').toLowerCase() === 'tersedia').length;
  const aktif = rList.filter(r => (r.status || '').toLowerCase() !== 'selesai').length;
  const pendapatan = pList.reduce((acc, p) => acc + Number(p.jumlah || 0), 0);

  $('#page').innerHTML = `
    <div class="row g-3 mb-4">
      <div class="col-md-3 col-6">
        <div class="kpi-card">
          <div class="kpi-label">Total Kendaraan</div>
          <div class="kpi-value">${vList.length}</div>
        </div>
      </div>
      <div class="col-md-3 col-6">
        <div class="kpi-card">
          <div class="kpi-label">Unit Tersedia</div>
          <div class="kpi-value text-success">${tersedia}</div>
        </div>
      </div>
      <div class="col-md-3 col-6">
        <div class="kpi-card">
          <div class="kpi-label">Rental Aktif</div>
          <div class="kpi-value text-primary">${aktif}</div>
        </div>
      </div>
      <div class="col-md-3 col-6">
        <div class="kpi-card">
          <div class="kpi-label">Total Pendapatan</div>
          <div class="kpi-value">${fmtRp(pendapatan)}</div>
        </div>
      </div>
    </div>
    <div class="table-card p-3">
      <h3 class="h6 fw-bold mb-3">Ringkasan Transaksi Terbaru</h3>
      <div class="table-responsive">
        <table class="table table-hover align-middle">
          <thead><tr><th>ID</th><th>Pelanggan</th><th>Kendaraan</th><th>Tgl Sewa</th><th>Status</th></tr></thead>
          <tbody>
            ${rList.slice(0, 5).map(r => `
              <tr>
                <td>#${r.id_rental || r.id || '-'}</td>
                <td>${r.nama_pelanggan || r.id_pelanggan || '-'}</td>
                <td>${r.nama_kendaraan || r.id_kendaraan || '-'}</td>
                <td>${r.tgl_sewa || '-'}</td>
                <td>${statusBadge(r.status || 'berjalan')}</td>
              </tr>
            `).join('') || '<tr><td colspan="5" class="text-center text-secondary py-3">Belum ada data transaksi</td></tr>'}
          </tbody>
        </table>
      </div>
    </div>
  `;
}

let state = { page: 1, limit: 20, search: '' };

function renderPagination(meta, onPageChange) {
  if (!meta || meta.total_pages <= 1) return '';
  const { page, total_pages, total_rows } = meta;
  return `
    <div class="d-flex justify-content-between align-items-center p-3 border-top small text-secondary">
      <span>Halaman <strong>${page}</strong> dari <strong>${total_pages}</strong> (total ${total_rows} data)</span>
      <div class="btn-group btn-group-sm">
        <button class="btn btn-outline-secondary" id="pgPrev" ${page <= 1 ? 'disabled' : ''}>Prev</button>
        <button class="btn btn-outline-secondary" id="pgNext" ${page >= total_pages ? 'disabled' : ''}>Next</button>
      </div>
    </div>
  `;
}


async function viewKendaraan() {
  const qs = new URLSearchParams({ page: state.page, limit: state.limit });
  if (state.search) qs.set('search', state.search);

  const res = await api('GET', `/kendaraan?${qs}`).catch(() => ({ data: [], meta: null }));
  const list = res.data || [];
  const meta = res.meta;

  $('#page').innerHTML = `
    <div class="d-flex justify-content-between align-items-center mb-3 gap-2 flex-wrap">
      <input id="searchBox" class="form-control form-control-sm" style="max-width: 260px" placeholder="Cari merk / plat nomor (Enter)..." value="${state.search}">
      <button class="btn btn-primary btn-sm" id="btnAdd"><i class="bi bi-plus-lg me-1"></i>Tambah Kendaraan</button>
    </div>
    <div class="table-card">
      <div class="table-responsive">
        <table class="table table-hover align-middle">
          <thead><tr><th>Plat</th><th>Merk / Model</th><th>Harga / Hari</th><th>Status</th><th class="text-end">Aksi</th></tr></thead>
          <tbody id="tbKendaraan">
            ${list.map(v => `
              <tr>
                <td class="fw-semibold">${v.plat_nomor || v.plat || '-'}</td>
                <td>${v.merk || ''} ${v.model || v.nama || ''}</td>
                <td>${fmtRp(v.harga_sewa || v.harga_per_hari || 0)}</td>
                <td>${statusBadge(v.status || 'tersedia')}</td>
                <td class="text-end">
                  <button class="btn btn-outline-danger btn-sm" data-del="${v.id_kendaraan || v.id}"><i class="bi bi-trash"></i></button>
                </td>
              </tr>
            `).join('') || '<tr><td colspan="5" class="text-center text-secondary py-4">Belum ada data kendaraan</td></tr>'}
          </tbody>
        </table>
      </div>
      ${renderPagination(meta)}
    </div>
  `;

  $('#searchBox').addEventListener('keydown', e => {
    if (e.key === 'Enter') {
      state.search = e.target.value.trim();
      state.page = 1;
      viewKendaraan();
    }
  });

  $('#pgPrev')?.addEventListener('click', () => { state.page--; viewKendaraan(); });
  $('#pgNext')?.addEventListener('click', () => { state.page++; viewKendaraan(); });


  $('#btnAdd').onclick = () => {
    openModal('Tambah Kendaraan', `
      <div class="mb-2"><label class="form-label small">Plat Nomor</label><input name="plat_nomor" class="form-control form-control-sm" required></div>
      <div class="mb-2"><label class="form-label small">Merk</label><input name="merk" class="form-control form-control-sm" required></div>
      <div class="mb-2"><label class="form-label small">Model</label><input name="model" class="form-control form-control-sm" required></div>
      <div class="mb-2"><label class="form-label small">Harga / Hari</label><input name="harga_per_hari" type="number" class="form-control form-control-sm" required></div>
    `, async data => {
      await api('POST', '/kendaraan', {
        ...data,
        harga_per_hari: Number(data.harga_per_hari),
      });
    });
  };

  document.querySelectorAll('[data-del]').forEach(btn => {
    btn.onclick = guard(async () => {
      if (!confirm('Hapus kendaraan ini?')) return;
      await api('DELETE', `/kendaraan/${btn.dataset.del}`);
      await render();
    });
  });
}


async function viewKatalog() {
  const res = await api('GET', '/kendaraan').catch(() => ({ data: [] }));
  const list = res.data || [];
  $('#page').innerHTML = `
    <div class="row g-3">
      ${list.map(v => `
        <div class="col-md-4 col-sm-6">
          <div class="vehicle-card">
            <div class="d-flex justify-content-between align-items-start mb-2">
              <strong class="fs-6">${v.merk || ''} ${v.model || v.nama || 'Kendaraan'}</strong>
              ${statusBadge(v.status || 'tersedia')}
            </div>
            <div class="text-secondary small mb-2">Plat: ${v.plat_nomor || '-'}</div>
            <div class="fw-bold text-primary mb-3">${fmtRp(v.harga_sewa || v.harga_per_hari || 0)} <span class="text-secondary fw-normal small">/ hari</span></div>
            <button class="btn btn-primary btn-sm mt-auto" data-sewa="${v.id_kendaraan || v.id}" ${(v.status || '').toLowerCase() !== 'tersedia' ? 'disabled' : ''}>
              Ajukan Sewa
            </button>
          </div>
        </div>
      `).join('') || '<div class="col-12 text-center text-secondary py-5">Belum ada kendaraan tersedia</div>'}
    </div>
  `;

  document.querySelectorAll('[data-sewa]').forEach(btn => {
    btn.onclick = () => {
      const user = JSON.parse(localStorage.getItem('user') || '{}');
      openModal('Ajukan Sewa Kendaraan', `
        <input type="hidden" name="id_kendaraan" value="${btn.dataset.sewa}">
        <input type="hidden" name="id_pelanggan" value="${user.id_pelanggan || user.id || ''}">
        <div class="mb-2"><label class="form-label small">Tanggal Mulai</label><input name="tgl_sewa" type="date" class="form-control form-control-sm" required></div>
        <div class="mb-2"><label class="form-label small">Tanggal Kembali</label><input name="tgl_kembali" type="date" class="form-control form-control-sm" required></div>
        <div class="mb-2">
          <label class="form-label small">Metode Pembayaran</label>
          <select name="metode" class="form-select form-select-sm" required>
            <option value="Transfer">Transfer</option>
            <option value="Tunai">Tunai</option>
            <option value="E-Wallet">E-Wallet</option>
            <option value="Kartu Kredit">Kartu Kredit</option>
          </select>
        </div>
      `, async data => {
        // 1. Buat data rental terlebih dahulu
        const rentalRes = await api('POST', '/rental', {
          id_pelanggan: Number(data.id_pelanggan),
          id_kendaraan: Number(data.id_kendaraan),
          id_karyawan: 1,
          tgl_sewa: data.tgl_sewa,
          tgl_kembali: data.tgl_kembali,
        });

        const rental = rentalRes.data || {};
        const idRental = rental.id_rental || rental.id;
        const totalBiaya = Number(rental.total_biaya || 0);

        // 2. Langsung catat pembayaran menggunakan id_rental & total_biaya dari response
        if (idRental) {
          await api('POST', '/pembayaran', {
            id_rental: Number(idRental),
            tgl_bayar: data.tgl_sewa,
            metode: data.metode,
            jumlah: totalBiaya,
          });
        }

        alert('Pengajuan sewa & pembayaran berhasil dikirim!');
      });
    };
  });
}

async function viewSimpleTable(endpoint, title, columns) {
  const qs = new URLSearchParams({ page: state.page, limit: state.limit });
  const res = await api('GET', `${endpoint}?${qs}`).catch(() => ({ data: [], meta: null }));
  const list = res.data || [];
  const meta = res.meta;

  $('#page').innerHTML = `
    <div class="table-card">
      <div class="p-3 border-bottom fw-semibold">${title}</div>
      <div class="table-responsive">
        <table class="table table-hover align-middle">
          <thead><tr>${columns.map(c => `<th>${c.label}</th>`).join('')}</tr></thead>
          <tbody>
            ${list.map(row => `<tr>${columns.map(c => `<td>${c.render ? c.render(row) : (row[c.key] ?? '-')}</td>`).join('')}</tr>`).join('') || `<tr><td colspan="${columns.length}" class="text-center text-secondary py-4">Belum ada data</td></tr>`}
          </tbody>
        </table>
      </div>
      ${renderPagination(meta)}
    </div>
  `;

  $('#pgPrev')?.addEventListener('click', guard(async () => {
    state.page--;
    await viewSimpleTable(endpoint, title, columns);
  }));
  $('#pgNext')?.addEventListener('click', guard(async () => {
    state.page++;
    await viewSimpleTable(endpoint, title, columns);
  }));
}


async function render() {
  const role = localStorage.getItem('role') || 'pegawai';
  const user = JSON.parse(localStorage.getItem('user') || '{}');
  const route = getCurrentRoute(role);

  $('#userName').textContent = user.nama || 'Pengguna';
  $('#userRole').textContent = role;
  renderMenu(role, route);

  const currentMenu = (MENUS[role] || []).find(m => m.id === route);
  $('#pageTitle').textContent = currentMenu ? currentMenu.label : 'Dashboard';

  if (route === 'dashboard') return viewDashboard();
  if (route === 'kendaraan') return viewKendaraan();
  if (route === 'katalog') return viewKatalog();
  if (route === 'pelanggan') return viewSimpleTable('/pelanggan', 'Data Pelanggan', [
    { key: 'nik', label: 'NIK' },
    { key: 'nama', label: 'Nama' },
    { key: 'no_hp', label: 'No. HP' },
    { key: 'alamat', label: 'Alamat' },
  ]);
  if (route === 'rental' || route === 'riwayat') return viewSimpleTable('/rental', 'Data Transaksi Rental', [
    { key: 'id_rental', label: 'ID' },
    { key: 'id_kendaraan', label: 'Kendaraan' },
    { key: 'tgl_sewa', label: 'Tgl Sewa' },
    { key: 'tgl_kembali', label: 'Tgl Kembali' },
    { label: 'Status', render: r => statusBadge(r.status || 'berjalan') },
  ]);
  if (route === 'pembayaran') return viewSimpleTable('/pembayaran', 'Data Pembayaran', [
    { key: 'id_pembayaran', label: 'ID' },
    { key: 'id_rental', label: 'ID Rental' },
    { label: 'Jumlah', render: p => fmtRp(p.jumlah) },
    { key: 'metode', label: 'Metode' },
    { label: 'Status', render: p => statusBadge(p.status || 'lunas') },
  ]);
}

$('#roleToggle').addEventListener('change', e => {
  const isPelanggan = e.target.value === 'pelanggan';
  $('#loginHint').textContent = isPelanggan
    ? 'Login pelanggan: nama atau no. HP dan NIK (16 digit)'
    : 'Login pegawai: nama dan ID karyawan';
  $('#uLabel').textContent = isPelanggan ? 'Nama atau No. HP' : 'Nama';
  $('#u').placeholder = isPelanggan ? 'Masukkan nama atau no. HP' : 'Masukkan nama';
  $('#pLabel').textContent = isPelanggan ? 'NIK (16 digit)' : 'ID karyawan';
  $('#p').placeholder = isPelanggan ? 'Masukkan 16 digit NIK' : 'Masukkan ID karyawan';
  if (isPelanggan) {
    $('#p').setAttribute('pattern', '[0-9]{16}');
    $('#p').setAttribute('title', '16 digit angka NIK');
  } else {
    $('#p').removeAttribute('pattern');
    $('#p').removeAttribute('title');
  }
});

async function start() {
  const logged = !!localStorage.getItem('token');
  $('#login').classList.toggle('d-none', logged);
  $('#app').classList.toggle('d-none', !logged);
  if (logged) await render();
}

$('#loginForm').addEventListener('submit', guard(async e => {
  e.preventDefault();
  const payload = Object.fromEntries(new FormData(e.target));
  const res = await api('POST', '/auth/login', payload);
  localStorage.setItem('token', res.data.token);
  localStorage.setItem('role', res.data.role);
  localStorage.setItem('user', JSON.stringify(res.data.user));
  await start();
}));

$('#logout').onclick = guard(async () => {
  await api('POST', '/auth/logout').catch(() => {});
  localStorage.removeItem('token');
  localStorage.removeItem('role');
  localStorage.removeItem('user');
  location.reload();
});


addEventListener('hashchange', guard(async () => {
  state = { page: 1, limit: 20, search: '' };
  await render();
}));
guard(start)();