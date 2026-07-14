let currentType = 'website'
let currentResult = null
let currentLogoPath = ''
let historyItems = []

const formTemplates = {
  website: `
    <div class="field-group">
      <label>URL Website</label>
      <input type="url" id="websiteUrl" placeholder="https://example.com" required>
    </div>
    <div class="field-group">
      <label>Label (opsional)</label>
      <input type="text" id="qrLabel" placeholder="Mis: Toko Online Saya">
    </div>
  `,
  text: `
    <div class="field-group">
      <label>Teks</label>
      <textarea id="textContent" placeholder="Tulis teks di sini..." required></textarea>
    </div>
    <div class="field-group">
      <label>Label (opsional)</label>
      <input type="text" id="qrLabel" placeholder="Mis: Catatan Penting">
    </div>
  `,
  wifi: `
    <div class="field-group"><label>SSID (Nama WiFi)</label><input type="text" id="wifiSsid" placeholder="Guest WiFi" required></div>
    <div class="field-group"><label>Password</label><input type="text" id="wifiPassword" placeholder="password123"></div>
    <div class="field-group">
      <label>Enkripsi</label>
      <select id="wifiEncryption">
        <option value="WPA">WPA/WPA2</option>
        <option value="WEP">WEP</option>
        <option value="nopass">Tanpa Password</option>
      </select>
    </div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: WiFi Kantor"></div>
  `,
  whatsapp: `
    <div class="field-group"><label>Nomor Telepon (tanpa 0, tanpa +62)</label><input type="text" id="whatsappPhone" placeholder="81234567890" required></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: CS WhatsApp"></div>
  `,
  email: `
    <div class="field-group"><label>Email Tujuan</label><input type="email" id="emailTo" placeholder="nama@example.com" required></div>
    <div class="field-group"><label>Subjek</label><input type="text" id="emailSubject" placeholder="Halo"></div>
    <div class="field-group"><label>Body Pesan</label><textarea id="emailBody" placeholder="Tulis pesan..."></textarea></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Email Customer Service"></div>
  `,
  phone: `
    <div class="field-group"><label>Nomor Telepon</label><input type="text" id="phoneNumber" placeholder="6281234567890" required></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Telepon Kantor"></div>
  `,
  sms: `
    <div class="field-group"><label>Nomor Tujuan</label><input type="text" id="smsPhone" placeholder="6281234567890" required></div>
    <div class="field-group"><label>Pesan</label><textarea id="smsMessage" placeholder="Tulis pesan SMS..."></textarea></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: SMS Promo"></div>
  `,
  vcard: `
    <div class="field-group"><label>Nama</label><input type="text" id="vcardName" placeholder="John Doe" required></div>
    <div class="field-group"><label>Perusahaan</label><input type="text" id="vcardOrg" placeholder="PT Contoh"></div>
    <div class="field-group"><label>Telepon</label><input type="text" id="vcardPhone" placeholder="+6281234567890"></div>
    <div class="field-group"><label>Email</label><input type="email" id="vcardEmail" placeholder="john@example.com"></div>
    <div class="field-group"><label>Website</label><input type="url" id="vcardUrl" placeholder="https://example.com"></div>
    <div class="field-group"><label>Alamat</label><input type="text" id="vcardAddress" placeholder="Jl. Merdeka No.1, Jakarta"></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Kartu Nama"></div>
  `,
  location: `
    <div class="field-group"><label>Latitude</label><input type="text" id="locationLat" placeholder="-6.2088" required></div>
    <div class="field-group"><label>Longitude</label><input type="text" id="locationLng" placeholder="106.8456" required></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Lokasi Toko"></div>
  `,
  event: `
    <div class="field-group"><label>Judul Acara</label><input type="text" id="eventTitle" placeholder="Rapat Tahunan" required></div>
    <div class="field-group"><label>Mulai</label><input type="datetime-local" id="eventStart" required></div>
    <div class="field-group"><label>Selesai</label><input type="datetime-local" id="eventEnd"></div>
    <div class="field-group"><label>Lokasi</label><input type="text" id="eventLocation" placeholder="Ruang A, Lt. 3"></div>
    <div class="field-group"><label>Deskripsi</label><textarea id="eventDescription" placeholder="Deskripsi acara..."></textarea></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Event Meetup"></div>
  `,
  pdf: `
    <div class="field-group"><label>URL File PDF</label><input type="url" id="pdfUrl" placeholder="https://example.com/file.pdf" required></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Brosur Produk"></div>
  `,
  image: `
    <div class="field-group"><label>URL Gambar</label><input type="url" id="imageUrl" placeholder="https://example.com/foto.jpg" required></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Portfolio"></div>
  `,
  video: `
    <div class="field-group"><label>URL Video</label><input type="url" id="videoUrl" placeholder="https://youtube.com/watch?v=xxx" required></div>
    <div class="field-group"><label>Label (opsional)</label><input type="text" id="qrLabel" placeholder="Mis: Video Tutorial"></div>
  `
}

document.querySelectorAll('.type-btn').forEach(btn => {
  btn.addEventListener('click', () => {
    document.querySelectorAll('.type-btn').forEach(b => b.classList.remove('active'))
    btn.classList.add('active')
    currentType = btn.dataset.type
    document.getElementById('formFields').innerHTML = formTemplates[currentType]
    document.getElementById('resultPanel').style.display = 'none'
  })
})

document.getElementById('formFields').innerHTML = formTemplates.website

document.getElementById('qrForm').addEventListener('submit', async (e) => {
  e.preventDefault()
  const btn = document.getElementById('btnGenerate')
  btn.disabled = true
  btn.textContent = 'Memproses...'

  try {
    const formData = new FormData()
    formData.append('type', currentType)
    formData.append('fgColor', document.getElementById('fgColor').value)
    formData.append('bgColor', document.getElementById('bgColor').value)
    formData.append('size', document.getElementById('qrSize').value)
    formData.append('ecLevel', document.getElementById('ecLevel').value)

    if (currentLogoPath) formData.append('logoPath', currentLogoPath)

    const label = document.getElementById('qrLabel')
    if (label) formData.append('label', label.value)

    const fields = document.querySelectorAll('#formFields input, #formFields textarea, #formFields select')
    fields.forEach(f => {
      if (f.id && f.id !== 'qrLabel') formData.append(f.id, f.value)
    })

    const params = new URLSearchParams()
    for (const [key, val] of formData.entries()) {
      params.append(key, val)
    }

    const res = await fetch('/api/generate', { method: 'POST', body: params })
    const data = await res.json()

    if (data.error) { alert(data.error); return }

    currentResult = data
    document.getElementById('qrImage').src = 'data:image/png;base64,' + data.qrData
    document.getElementById('resultPanel').style.display = 'block'
    loadHistory()
  } catch (err) {
    alert('Gagal: ' + err.message)
  } finally {
    btn.disabled = false
    btn.innerHTML = '<span class="btn-icon">&#9632;</span> Generate QR Code'
  }
})

document.getElementById('logoInput').addEventListener('change', async (e) => {
  const file = e.target.files[0]
  if (!file) return

  const preview = document.getElementById('logoPreview')
  preview.innerHTML = '<div style="color:#999;font-size:12px">Mengupload...</div>'

  const formData = new FormData()
  formData.append('logo', file)

  try {
    const res = await fetch('/api/upload-logo', { method: 'POST', body: formData })
    const data = await res.json()
    if (data.error) { preview.innerHTML = ''; alert(data.error); return }
    currentLogoPath = data.path
    preview.innerHTML = `<img src="${data.path}?t=${Date.now()}" alt="logo">`
  } catch (err) {
    preview.innerHTML = ''
    alert('Gagal upload logo: ' + err.message)
  }
})

async function downloadQR(format) {
  if (!currentResult) return
  try {
    const formData = new URLSearchParams()
    formData.append('type', currentType)
    formData.append('fgColor', document.getElementById('fgColor').value)
    formData.append('bgColor', document.getElementById('bgColor').value)
    formData.append('size', document.getElementById('qrSize').value)
    formData.append('ecLevel', document.getElementById('ecLevel').value)
    if (currentLogoPath) formData.append('logoPath', currentLogoPath)

    const fields = document.querySelectorAll('#formFields input, #formFields textarea, #formFields select')
    fields.forEach(f => { if (f.id) formData.append(f.id, f.value) })

    const res = await fetch(`/api/generate?dl=${format}`, {
      method: 'POST',
      body: formData
    })
    if (!res.ok) { alert('Gagal download'); return }

    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `qrcode_${currentResult.id}.${format}`
    a.click()
    URL.revokeObjectURL(url)
  } catch (err) {
    alert('Gagal download: ' + err.message)
  }
}

async function copyLink() {
  if (!currentResult) return
  try {
    await navigator.clipboard.writeText(currentResult.content)
    alert('Tautan QR berhasil disalin!')
  } catch {
    prompt('Salin tautan ini:', currentResult.content)
  }
}

async function shareQR() {
  if (!currentResult) return
  const qrEl = document.getElementById('qrImage')
  if (navigator.share) {
    try {
      const res = await fetch(qrEl.src)
      const blob = await res.blob()
      const file = new File([blob], `qrcode_${currentResult.id}.png`, { type: 'image/png' })
      await navigator.share({ title: 'QR Code', text: currentResult.content, files: [file] })
    } catch { /* user cancelled */ }
  } else {
    alert('Bagikan QR: ' + currentResult.content)
  }
}

async function loadHistory() {
  const search = document.getElementById('searchInput').value
  try {
    const res = await fetch('/api/history?search=' + encodeURIComponent(search))
    const items = await res.json()
    historyItems = items
    const list = document.getElementById('historyList')

    if (items.length === 0) {
      list.innerHTML = '<div class="history-empty">Tidak ada riwayat ditemukan.</div>'
      return
    }

    list.innerHTML = items.map(item => `
      <div class="history-item" onclick="restoreFromHistory('${item.id}')">
        <div class="h-type">${item.type} ${item.favorite ? '<span class="h-fav">&#9733;</span>' : ''}</div>
        <div class="h-content">${escapeHtml(item.label || item.content)}</div>
        <div class="h-time">${new Date(item.created_at).toLocaleString('id-ID')}</div>
        <div class="h-actions" onclick="event.stopPropagation()">
          <button onclick="toggleFav('${item.id}')">${item.favorite ? '&#9733;' : '&#9734;'}</button>
          <button onclick="deleteItem('${item.id}')">&#10005;</button>
        </div>
      </div>
    `).join('')
  } catch { /* ignore */ }
}

function escapeHtml(t) {
  const d = document.createElement('div')
  d.textContent = t
  return d.innerHTML
}

async function restoreFromHistory(id) {
  const item = historyItems.find(i => i.id === id)
  if (!item) return

  document.querySelectorAll('.type-btn').forEach(b => b.classList.remove('active'))
  const targetBtn = document.querySelector(`.type-btn[data-type="${item.type}"]`)
  if (targetBtn) {
    targetBtn.classList.add('active')
    currentType = item.type
    document.getElementById('formFields').innerHTML = formTemplates[currentType]
  }

  const labelField = document.getElementById('qrLabel')
  if (labelField && item.label) labelField.value = item.label

  if (item.qrData) {
    currentResult = { id: item.id, content: item.content, qrData: item.qrData }
    document.getElementById('qrImage').src = 'data:image/png;base64,' + item.qrData
    document.getElementById('resultPanel').style.display = 'block'
    if (item.fgColor) document.getElementById('fgColor').value = item.fgColor
    if (item.bgColor) document.getElementById('bgColor').value = item.bgColor
    if (item.size) document.getElementById('qrSize').value = item.size
    if (item.ecLevel) document.getElementById('ecLevel').value = item.ecLevel
  } else {
    const params = new URLSearchParams()
    params.append('type', item.type)
    params.append('content', item.content)
    params.append('fgColor', document.getElementById('fgColor').value)
    params.append('bgColor', document.getElementById('bgColor').value)
    params.append('size', document.getElementById('qrSize').value)
    params.append('ecLevel', document.getElementById('ecLevel').value)
    const res = await fetch('/api/generate', { method: 'POST', body: params })
    const data = await res.json()
    if (!data.error) {
      currentResult = data
      document.getElementById('qrImage').src = 'data:image/png;base64,' + data.qrData
      document.getElementById('resultPanel').style.display = 'block'
    }
  }
}

async function toggleFav(id) {
  await fetch('/api/favorite/' + id, { method: 'PUT' })
  loadHistory()
}

async function deleteItem(id) {
  await fetch('/api/history/' + id, { method: 'DELETE' })
  loadHistory()
}

loadHistory()
setInterval(loadHistory, 10000)
