const app = getApp()

Page({
  data: {
    records: [],
    filterType: 'all', // all, sex, masturbation
    startDate: '',
    endDate: '',
    isLoading: false,
    hasMore: true,
    page: 1,
    size: 20
  },

  onLoad(options) {
    this.setDefaultDates()
    // 如果传入了date参数，设置日期范围为该日期
    if (options.date) {
      this.setData({
        startDate: options.date,
        endDate: options.date
      })
    }
    this.loadRecords()
  },

  onShow() {
    this.refreshData()
  },

  // 设置默认日期范围（最近30天）
  setDefaultDates() {
    const endDate = new Date()
    const startDate = new Date()
    startDate.setDate(startDate.getDate() - 30)

    this.setData({
      startDate: this.formatDate(startDate),
      endDate: this.formatDate(endDate)
    })
  },

  // 格式化日期
  formatDate(date) {
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  },

  // 加载记录
  loadRecords(isRefresh = false) {
    if (this.data.isLoading) return

    this.setData({ isLoading: true })

    if (isRefresh) {
      this.setData({ page: 1, records: [], hasMore: true })
    }

    // 从本地存储读取记录
    const allRecords = wx.getStorageSync('records') || []

    // 根据日期范围过滤
    let filteredRecords = allRecords.filter(r => {
      const recordDate = r.record_time.split(' ')[0]
      return recordDate >= this.data.startDate && recordDate <= this.data.endDate
    })

    // 根据筛选条件过滤
    if (this.data.filterType !== 'all') {
      filteredRecords = filteredRecords.filter(r => r.type === this.data.filterType)
    }

    // 按时间倒序排列
    filteredRecords.sort((a, b) => new Date(b.record_time) - new Date(a.record_time))

    // 处理记录数据格式
    const processedRecords = filteredRecords.map(r => {
      const [date, time] = r.record_time.split(' ')
      return {
        ...r,
        date: date,
        time: time ? time.substring(0, 5) : '', // 只显示时:分
        partners: r.partners || [],
        positions: r.positions || []
      }
    })

    this.setData({
      records: processedRecords,
      hasMore: false,
      isLoading: false
    })

    wx.stopPullDownRefresh()
  },

  // 刷新数据
  refreshData() {
    this.loadRecords(true)
  },

  // 切换筛选类型
  switchFilter(e) {
    const type = e.currentTarget.dataset.type
    this.setData({ filterType: type })
    this.loadRecords(true)
  },

  // 选择开始日期
  onStartDateChange(e) {
    this.setData({ startDate: e.detail.value })
    this.loadRecords(true)
  },

  // 选择结束日期
  onEndDateChange(e) {
    this.setData({ endDate: e.detail.value })
    this.loadRecords(true)
  },

  // 添加记录
  addRecord(e) {
    const type = e.currentTarget.dataset.type
    wx.navigateTo({
      url: `/pages/records/add?type=${type}`
    })
  },

  // 查看记录详情
  viewRecord(e) {
    const id = e.currentTarget.dataset.id
    const type = e.currentTarget.dataset.type
    wx.navigateTo({
      url: `/pages/records/detail?id=${id}&type=${type}`
    })
  },

  // 删除记录
  deleteRecord(e) {
    const { id, type } = e.currentTarget.dataset

    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条记录吗？',
      confirmColor: '#FF6B9D',
      success: (res) => {
        if (res.confirm) {
          this.doDeleteRecord(id, type)
        }
      }
    })
  },

  // 执行删除
  doDeleteRecord(id, type) {
    wx.showLoading({ title: '删除中...' })

    // 从本地存储删除记录
    const allRecords = wx.getStorageSync('records') || []
    const updatedRecords = allRecords.filter(r => !(r.id === id && r.type === type))
    wx.setStorageSync('records', updatedRecords)

    wx.hideLoading()
    wx.showToast({
      title: '删除成功',
      icon: 'success'
    })
    this.refreshData()
  },

  // 下拉刷新
  onPullDownRefresh() {
    this.refreshData()
  },

  // 上拉加载更多
  onReachBottom() {
    if (this.data.hasMore && !this.data.isLoading) {
      this.setData({ page: this.data.page + 1 })
      this.loadRecords()
    }
  }
})
