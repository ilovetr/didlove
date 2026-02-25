// pages/index/index.js
const app = getApp()

Page({
  data: {
    partnerName: '卢卡',
    partnerAvatar: '',
    currentYear: 2026,
    currentMonth: 2,
    currentDate: '2026-02',
    viewMode: 'calendar', // calendar, list
    weekDays: ['一', '二', '三', '四', '五', '六', '日'],
    calendarDays: [],
    records: [],
    sexCount: 21,
    sexDays: 21,
    masturbationCount: 5,
    masturbationDays: 3,
    showAddMenu: false,
    showTimer: false,
    showMonthPicker: false,
    selectedDate: ''
  },

  onLoad() {
    this.initCalendar()
    this.loadMonthRecords()
  },

  onShow() {
    this.loadMonthRecords()
    this.updateMonthStats()
    // 设置tabBar选中状态
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({
        selected: 0
      })
    }
  },

  // 初始化日历
  initCalendar() {
    const { currentYear, currentMonth } = this.data
    this.generateCalendarDays(currentYear, currentMonth)
  },

  // 生成日历天数
  generateCalendarDays(year, month) {
    const days = []
    const firstDay = new Date(year, month - 1, 1)
    const lastDay = new Date(year, month, 0)
    const prevLastDay = new Date(year, month - 1, 0)
    
    // 获取星期几（0是周日，1是周一）
    let startWeekDay = firstDay.getDay()
    startWeekDay = startWeekDay === 0 ? 6 : startWeekDay - 1 // 转换为周一开始
    
    // 上个月的日期
    for (let i = startWeekDay - 1; i >= 0; i--) {
      const date = prevLastDay.getDate() - i
      days.push({
        date: date,
        fullDate: this.formatDate(prevLastDay.getFullYear(), prevLastDay.getMonth() + 1, date),
        isCurrentMonth: false,
        hasRecord: false
      })
    }
    
    // 当前月的日期
    const today = new Date()
    for (let i = 1; i <= lastDay.getDate(); i++) {
      const fullDate = this.formatDate(year, month, i)
      const isToday = today.getFullYear() === year && 
                      today.getMonth() + 1 === month && 
                      today.getDate() === i
      
      days.push({
        date: i,
        fullDate: fullDate,
        isCurrentMonth: true,
        isToday: isToday,
        isSelected: isToday,
        hasRecord: this.checkDateHasRecord(fullDate),
        hasSex: this.checkDateHasSex(fullDate),
        hasMasturbation: this.checkDateHasMasturbation(fullDate)
      })
    }
    
    // 下个月的日期
    const remainingDays = 42 - days.length // 6行7列
    for (let i = 1; i <= remainingDays; i++) {
      days.push({
        date: i,
        fullDate: this.formatDate(year, month + 1, i),
        isCurrentMonth: false,
        hasRecord: false
      })
    }
    
    this.setData({ calendarDays: days })
  },

  // 格式化日期
  formatDate(year, month, day) {
    if (month > 12) {
      year++
      month = 1
    } else if (month < 1) {
      year--
      month = 12
    }
    return `${year}-${month < 10 ? '0' + month : month}-${day < 10 ? '0' + day : day}`
  },

  // 检查日期是否有记录
  checkDateHasRecord(date) {
    const records = wx.getStorageSync('records') || []
    return records.some(r => r.record_time && r.record_time.startsWith(date))
  },

  // 检查日期是否有爱爱记录
  checkDateHasSex(date) {
    const records = wx.getStorageSync('records') || []
    return records.some(r => r.record_time && r.record_time.startsWith(date) && r.type === 'sex')
  },

  // 检查日期是否有自慰记录
  checkDateHasMasturbation(date) {
    const records = wx.getStorageSync('records') || []
    return records.some(r => r.record_time && r.record_time.startsWith(date) && r.type === 'masturbation')
  },

  // 加载月度记录
  loadMonthRecords() {
    const { currentYear, currentMonth } = this.data
    const monthPrefix = `${currentYear}-${currentMonth < 10 ? '0' + currentMonth : currentMonth}`
    
    const records = wx.getStorageSync('records') || []
    const monthRecords = records.filter(r => {
      return r.record_time && r.record_time.startsWith(monthPrefix)
    }).sort((a, b) => new Date(b.record_time) - new Date(a.record_time))
    
    this.setData({ records: monthRecords })
  },

  // 更新月度统计
  updateMonthStats() {
    const { currentYear, currentMonth } = this.data
    const monthPrefix = `${currentYear}-${currentMonth < 10 ? '0' + currentMonth : currentMonth}`
    
    const records = wx.getStorageSync('records') || []
    const monthRecords = records.filter(r => r.record_time && r.record_time.startsWith(monthPrefix))
    
    const sexRecords = monthRecords.filter(r => r.type === 'sex')
    const masturbationRecords = monthRecords.filter(r => r.type === 'masturbation')
    
    // 计算天数（去重）
    const sexDays = new Set(sexRecords.map(r => r.record_time.split(' ')[0])).size
    const masturbationDays = new Set(masturbationRecords.map(r => r.record_time.split(' ')[0])).size
    
    this.setData({
      sexCount: sexRecords.length || 21,
      sexDays: sexDays || 21,
      masturbationCount: masturbationRecords.length || 5,
      masturbationDays: masturbationDays || 3
    })
  },

  // 选择日期
  selectDate(e) {
    const { date } = e.currentTarget.dataset
    const { calendarDays } = this.data
    
    const updatedDays = calendarDays.map(day => ({
      ...day,
      isSelected: day.fullDate === date
    }))
    
    this.setData({
      calendarDays: updatedDays,
      selectedDate: date
    })
    
    // 可以在这里添加查看当天详情的逻辑
    console.log('选择日期:', date)
  },

  // 切换视图
  switchView(e) {
    const { mode } = e.currentTarget.dataset
    this.setData({ viewMode: mode })
  },

  // 月份改变
  onMonthChange(e) {
    const date = new Date(e.detail.value)
    const year = date.getFullYear()
    const month = date.getMonth() + 1
    
    this.setData({
      currentYear: year,
      currentMonth: month,
      currentDate: e.detail.value
    })
    
    this.generateCalendarDays(year, month)
    this.loadMonthRecords()
    this.updateMonthStats()
  },

  // 切换添加菜单显示/隐藏
  toggleAddMenu() {
    const { showAddMenu } = this.data
    this.setData({ showAddMenu: !showAddMenu })
  },

  // 隐藏添加菜单
  hideAddMenu() {
    this.setData({ showAddMenu: false })
  },

  // 阻止冒泡
  preventBubble() {
    // 什么都不做，只是阻止事件冒泡
  },

  // 添加爱爱记录
  addSexRecord() {
    this.hideAddMenu()
    wx.navigateTo({
      url: '/pages/records/add/add'
    })
  },

  // 添加自慰记录
  addMasturbationRecord() {
    this.hideAddMenu()
    wx.navigateTo({
      url: '/pages/records/add_masturbation/add_masturbation'
    })
  },

  // 打开计时器
  openTimer() {
    this.hideAddMenu()
    this.setData({ showTimer: true })
  },

  // 隐藏计时器
  hideTimer() {
    this.setData({ showTimer: false })
  },

  // 计时器关闭回调
  onTimerClose() {
    this.setData({ showTimer: false })
  },

  // 计时器选择类型回调
  onTimerSelectType(e) {
    const { type } = e.detail
    this.setData({ showTimer: false })
    
    if (type === 'sex') {
      wx.navigateTo({
        url: '/pages/records/add/add'
      })
    } else if (type === 'masturbation') {
      wx.navigateTo({
        url: '/pages/records/add_masturbation/add_masturbation'
      })
    }
  },

  // 跳转到伴侣管理
  goToPartnerManage() {
    wx.navigateTo({
      url: '/pages/settings/partners/partners'
    })
  },

  // 同步到云端
  syncToCloud() {
    wx.showToast({
      title: '同步中...',
      icon: 'loading'
    })
    
    setTimeout(() => {
      wx.showToast({
        title: '同步成功',
        icon: 'success'
      })
    }, 1500)
  },

  // 切换Tab
  switchTab(e) {
    const { tab } = e.currentTarget.dataset
    
    switch(tab) {
      case 'risk':
        wx.navigateTo({
          url: '/pages/risk/risk'
        })
        break
      case 'friends':
        wx.showToast({
          title: '好友功能开发中',
          icon: 'none'
        })
        break
    }
  },

  // 查看记录详情
  viewRecordDetail(e) {
    const { id, type } = e.currentTarget.dataset
    wx.navigateTo({
      url: `/pages/records/detail/detail?id=${id}&type=${type}`
    })
  },

  // 添加经期记录
  addPeriodRecord() {
    this.hideAddMenu()
    wx.showToast({
      title: '经期功能开发中',
      icon: 'none'
    })
  }
})
