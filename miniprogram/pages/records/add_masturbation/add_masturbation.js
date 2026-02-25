const app = getApp()

Page({
  data: {
    recordTime: '',
    // 时间选择器
    timeRange: [[], [], [], [], []],
    timeIndex: [0, 0, 0, 0, 0],
    duration: 15,
    ejaculationCount: '',
    score: 0,
    photos: [],
    isSubmitting: false,

    ejaculationOptions: [
      { value: '0', label: '无' },
      { value: '1', label: '1次' },
      { value: '2', label: '2次' },
      { value: '3', label: '3次' },
      { value: '3+', label: '3次以上' }
    ],

    starList: [1, 2, 3, 4, 5]
  },

  onLoad(options) {
    this.initRecordTime()
    // 加载最近一次同类型记录信息
    this.loadLastRecord()
    // 如果传入了duration参数，使用传入的值
    if (options.duration) {
      const duration = parseInt(options.duration)
      this.setData({
        duration: duration
      })
    }
  },

  // 加载最近一次同类型记录信息
  loadLastRecord() {
    const records = wx.getStorageSync('records') || []
    // 筛选自慰记录并按时间倒序排列
    const masturbationRecords = records
      .filter(r => r.type === 'masturbation')
      .sort((a, b) => new Date(b.record_time) - new Date(a.record_time))
    
    if (masturbationRecords.length > 0) {
      const lastRecord = masturbationRecords[0]
      
      this.setData({
        duration: lastRecord.duration || 15,
        ejaculationCount: lastRecord.ejaculation_count || '',
        score: lastRecord.score || 0
      })
    }
  },

  initRecordTime() {
    const now = new Date()
    const timeStr = this.formatDateTime(now)

    // 生成时间选择器范围
    const years = []
    const months = []
    const days = []
    const hours = []
    const minutes = []

    // 年份（前后5年）
    const currentYear = now.getFullYear()
    for (let i = currentYear - 5; i <= currentYear + 5; i++) {
      years.push(i + '年')
    }

    // 月份
    for (let i = 1; i <= 12; i++) {
      months.push(i + '月')
    }

    // 日期（根据月份动态生成，这里先用31天）
    for (let i = 1; i <= 31; i++) {
      days.push(i + '日')
    }

    // 小时
    for (let i = 0; i < 24; i++) {
      hours.push(String(i).padStart(2, '0') + '时')
    }

    // 分钟
    for (let i = 0; i < 60; i++) {
      minutes.push(String(i).padStart(2, '0') + '分')
    }

    const timeRange = [years, months, days, hours, minutes]

    // 计算当前时间的索引
    const yearIndex = years.findIndex(y => y === currentYear + '年')
    const monthIndex = now.getMonth()
    const dayIndex = now.getDate() - 1
    const hourIndex = now.getHours()
    const minuteIndex = now.getMinutes()
    const timeIndex = [yearIndex, monthIndex, dayIndex, hourIndex, minuteIndex]

    this.setData({
      recordTime: timeStr,
      timeRange: timeRange,
      timeIndex: timeIndex
    })
  },

  formatDateTime(date) {
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    const hours = String(date.getHours()).padStart(2, '0')
    const minutes = String(date.getMinutes()).padStart(2, '0')
    return `${year}-${month}-${day} ${hours}:${minutes}`
  },

  onTimeChange(e) {
    const value = e.detail.value
    const timeRange = this.data.timeRange

    const year = timeRange[0][value[0]].replace('年', '')
    const month = timeRange[1][value[1]].replace('月', '').padStart(2, '0')
    const day = timeRange[2][value[2]].replace('日', '').padStart(2, '0')
    const hour = timeRange[3][value[3]].replace('时', '')
    const minute = timeRange[4][value[4]].replace('分', '')

    const timeStr = `${year}-${month}-${day} ${hour}:${minute}`

    this.setData({
      recordTime: timeStr,
      timeIndex: value
    })
  },

  // 时间列变化（处理月份变化时更新日期）
  onTimeColumnChange(e) {
    const { column, value } = e.detail

    if (column === 1) { // 月份变化
      const month = value + 1
      const daysInMonth = new Date(2024, month, 0).getDate()
      const days = []
      for (let i = 1; i <= daysInMonth; i++) {
        days.push(i + '日')
      }

      const timeRange = this.data.timeRange
      timeRange[2] = days

      this.setData({
        timeRange: timeRange
      })
    }
  },

  onDurationChange(e) {
    this.setData({ duration: e.detail.value })
  },

  onEjaculationCountSelect(e) {
    const value = e.currentTarget.dataset.value
    this.setData({ ejaculationCount: value })
  },

  onScoreSelect(e) {
    const score = parseInt(e.currentTarget.dataset.score)
    this.setData({ score: score })
  },

  // 添加照片
  onAddPhoto() {
    wx.chooseImage({
      count: 9 - this.data.photos.length,
      sizeType: ['compressed'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const photos = this.data.photos.concat(res.tempFilePaths)
        this.setData({
          photos: photos
        })
      }
    })
  },

  // 删除照片
  onDeletePhoto(e) {
    const index = e.currentTarget.dataset.index
    const photos = this.data.photos.filter((_, i) => i !== index)
    this.setData({
      photos: photos
    })
  },

  onSave() {
    this.setData({ isSubmitting: true })

    const data = {
      record_time: this.data.recordTime,
      duration: parseInt(this.data.duration),
      ejaculation_count: this.data.ejaculationCount,
      score: this.data.score,
      photos: this.data.photos
    }

    // 保存到本地存储
    this.saveToLocalStorage(data, 'masturbation')
  },

  // 保存到本地存储
  saveToLocalStorage(data, type) {
    const records = wx.getStorageSync('records') || []
    const newRecord = {
      id: Date.now().toString(),
      type: type,
      ...data,
      created_at: new Date().toISOString()
    }
    records.push(newRecord)
    wx.setStorageSync('records', records)

    wx.showToast({
      title: '保存成功',
      icon: 'success'
    })
    this.setData({ isSubmitting: false })
    setTimeout(() => {
      wx.navigateBack()
    }, 1500)
  },

  // 真实API保存（预留）
  saveToAPI(data) {
    wx.request({
      url: `${app.globalData.baseUrl}/records/masturbation`,
      method: 'POST',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`,
        'Content-Type': 'application/json'
      },
      data: data,
      success: (res) => {
        if (res.data.code === 200) {
          wx.showToast({ title: '保存成功', icon: 'success' })
          setTimeout(() => wx.navigateBack(), 1500)
        } else {
          wx.showToast({ title: res.data.message || '保存失败', icon: 'none' })
        }
      },
      fail: () => {
        wx.showToast({ title: '网络错误', icon: 'none' })
      },
      complete: () => {
        this.setData({ isSubmitting: false })
      }
    })
  },

  goBack() {
    wx.navigateBack()
  }
})
