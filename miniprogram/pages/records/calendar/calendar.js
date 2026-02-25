const app = getApp()

Page({
  data: {
    currentYear: 2026,
    currentMonth: 1,
    currentMonthName: '1月',
    weekDays: ['日', '一', '二', '三', '四', '五', '六'],
    calendarDays: [],
    selectedDate: null,
    records: {},
    isLinkEnabled: true,
    viewMode: 'calendar'
  },

  onLoad() {
    this.initCalendar()
    this.loadMonthRecords()
  },

  onShow() {
    this.loadMonthRecords()
  },

  // 初始化日历
  initCalendar() {
    const now = new Date()
    this.setData({
      currentYear: now.getFullYear(),
      currentMonth: now.getMonth() + 1,
      currentMonthName: `${now.getMonth() + 1}月`
    })
    this.generateCalendarDays()
  },

  // 生成日历天数
  generateCalendarDays() {
    const { currentYear, currentMonth } = this.data
    const daysInMonth = new Date(currentYear, currentMonth, 0).getDate()
    const firstDayOfMonth = new Date(currentYear, currentMonth - 1, 1).getDay()
    
    const days = []
    
    // 填充空白
    for (let i = 0; i < firstDayOfMonth; i++) {
      days.push({ day: '', date: '', type: 'empty' })
    }
    
    // 填充日期
    for (let i = 1; i <= daysInMonth; i++) {
      const date = `${currentYear}-${String(currentMonth).padStart(2, '0')}-${String(i).padStart(2, '0')}`
      days.push({
        day: i,
        date: date,
        type: 'day'
      })
    }
    
    this.setData({ calendarDays: days })
  },

  // 加载月度记录
  loadMonthRecords() {
    const { currentYear, currentMonth } = this.data
    
    // 从本地存储读取记录
    const allRecords = wx.getStorageSync('records') || []
    
    // 过滤当前月份的记录
    const monthStr = `${currentYear}-${String(currentMonth).padStart(2, '0')}`
    const monthRecords = allRecords.filter(r => {
      const recordDate = r.record_time.split(' ')[0]
      return recordDate.startsWith(monthStr)
    })
    
    // 按日期分组
    const recordsMap = {}
    monthRecords.forEach(r => {
      const date = r.record_time.split(' ')[0]
      if (!recordsMap[date]) {
        recordsMap[date] = {
          hasSex: false,
          hasMasturbation: false,
          records: []
        }
      }
      recordsMap[date].records.push(r)
      if (r.type === 'sex') {
        recordsMap[date].hasSex = true
      } else if (r.type === 'masturbation') {
        recordsMap[date].hasMasturbation = true
      }
    })
    
    this.setData({
      records: recordsMap
    })
  },

  // 获取日期记录状态
  getDateStatus(date) {
    const record = this.data.records[date]
    if (!record) return ''
    
    if (record.hasSex && record.hasMasturbation) {
      return 'both'
    } else if (record.hasSex) {
      return 'sex'
    } else if (record.hasMasturbation) {
      return 'masturbation'
    }
    return ''
  },

  // 切换月份
  changeMonth(e) {
    const direction = e.currentTarget.dataset.direction
    let { currentYear, currentMonth } = this.data
    
    if (direction === 'prev') {
      currentMonth--
      if (currentMonth < 1) {
        currentMonth = 12
        currentYear--
      }
    } else {
      currentMonth++
      if (currentMonth > 12) {
        currentMonth = 1
        currentYear++
      }
    }
    
    this.setData({
      currentYear,
      currentMonth,
      currentMonthName: `${currentMonth}月`
    })
    
    this.generateCalendarDays()
    this.loadMonthRecords()
  },

  // 选择日期
  onDateSelect(e) {
    const date = e.currentTarget.dataset.date
    if (!date) return
    
    this.setData({ selectedDate: date })
    
    // 显示该日期的记录
    this.showDateRecords(date)
  },

  // 显示日期记录
  showDateRecords(date) {
    const record = this.data.records[date]
    if (!record) {
      wx.showToast({
        title: '该日期无记录',
        icon: 'none'
      })
      return
    }
    
    // 跳转到记录列表页，显示该日期的记录
    wx.navigateTo({
      url: `/pages/records/records?date=${date}`
    })
  },

  // 长按日期快速添加
  onDateLongPress(e) {
    const date = e.currentTarget.dataset.date
    if (!date) return
    
    wx.showActionSheet({
      itemList: ['添加爱爱记录', '添加自慰记录'],
      success: (res) => {
        if (res.tapIndex === 0) {
          wx.navigateTo({
            url: `/pages/records/add/add?date=${date}`
          })
        } else if (res.tapIndex === 1) {
          wx.navigateTo({
            url: `/pages/records/add_masturbation/add_masturbation?date=${date}`
          })
        }
      }
    })
  },

  // 切换视图模式
  toggleViewMode() {
    const newMode = this.data.viewMode === 'calendar' ? 'list' : 'calendar'
    this.setData({ viewMode: newMode })
    
    if (newMode === 'list') {
      wx.redirectTo({
        url: '/pages/records/records'
      })
    }
  },

  // 同步到云端
  syncToCloud() {
    wx.showActionSheet({
      itemList: ['同步本月记录', '同步全部记录'],
      success: (res) => {
        if (res.tapIndex === 0) {
          this.syncMonthRecords()
        } else if (res.tapIndex === 1) {
          this.syncAllRecords()
        }
      }
    })
  },

  // 同步月度记录
  syncMonthRecords() {
    const { currentYear, currentMonth } = this.data
    
    wx.showLoading({ title: '同步中...' })
    
    wx.request({
      url: `${app.globalData.baseUrl}/records/sync`,
      method: 'POST',
      data: {
        year: currentYear,
        month: currentMonth
      },
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.data.code === 200) {
          wx.showToast({
            title: '同步成功',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: res.data.message || '同步失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        wx.hideLoading()
      }
    })
  },

  // 同步全部记录
  syncAllRecords() {
    wx.showLoading({ title: '同步中...' })
    
    wx.request({
      url: `${app.globalData.baseUrl}/records/sync-all`,
      method: 'POST',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.data.code === 200) {
          wx.showToast({
            title: '同步成功',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: res.data.message || '同步失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        wx.hideLoading()
      }
    })
  },

  // 管理云端记录
  manageCloudRecords() {
    wx.navigateTo({
      url: '/pages/records/cloud/cloud'
    })
  },

  // 返回上一页
  goBack() {
    wx.navigateBack()
  }
})
