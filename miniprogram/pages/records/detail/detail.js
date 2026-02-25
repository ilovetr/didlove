const app = getApp()

Page({
  data: {
    recordId: '',
    recordType: '', // 'sex' 或 'masturbation'
    record: null,
    isLoading: true,
    starList: [1, 2, 3, 4, 5]
  },

  onLoad(options) {
    const { id, type } = options
    this.setData({
      recordId: id,
      recordType: type
    })
    this.loadRecordDetail()
  },

  // 加载记录详情（从本地存储读取）
  loadRecordDetail() {
    const { recordId, recordType } = this.data

    // 从本地存储读取记录
    const records = wx.getStorageSync('records') || []
    const record = records.find(r => r.id === recordId && r.type === recordType)

    if (record) {
      this.setData({
        record: record,
        isLoading: false
      })
    } else {
      wx.showToast({
        title: '记录不存在',
        icon: 'none'
      })
      setTimeout(() => {
        wx.navigateBack()
      }, 1500)
    }
  },

  // 编辑记录
  onEdit() {
    const { recordId, recordType } = this.data
    wx.navigateTo({
      url: `/pages/records/add/add?type=${recordType}&id=${recordId}&mode=edit`
    })
  },

  // 删除记录
  onDelete() {
    wx.showModal({
      title: '确认删除',
      content: '确定要删除这条记录吗？删除后无法恢复。',
      confirmColor: '#E74C3C',
      success: (res) => {
        if (res.confirm) {
          this.deleteRecord()
        }
      }
    })
  },

  // 执行删除（从本地存储删除）
  deleteRecord() {
    const { recordId, recordType } = this.data

    // 从本地存储删除记录
    let records = wx.getStorageSync('records') || []
    records = records.filter(r => !(r.id === recordId && r.type === recordType))
    wx.setStorageSync('records', records)

    wx.showToast({
      title: '删除成功',
      icon: 'success'
    })
    setTimeout(() => {
      wx.navigateBack()
    }, 1500)
  },

  // 预览照片
  onPreviewPhoto(e) {
    const { url } = e.currentTarget.dataset
    const photos = this.data.record.photos || []
    
    wx.previewImage({
      current: url,
      urls: photos
    })
  },

  // 返回上一页
  goBack() {
    wx.navigateBack()
  }
})
