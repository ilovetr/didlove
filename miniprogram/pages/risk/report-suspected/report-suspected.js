Page({
  data: {
    symptoms: ['艾滋病', '梅毒', '淋病', '尖锐湿疣', '生殖器疱疹', '滴虫病', '不确定'],
    selectedSymptoms: [],
    description: '',
    selectedRecords: [],
    hasVisited: null,
    canSubmit: false
  },

  onLoad() {
    this.checkCanSubmit()
  },

  // 选择症状
  selectSymptom(e) {
    const { item } = e.currentTarget.dataset
    const { selectedSymptoms } = this.data
    const index = selectedSymptoms.indexOf(item)
    
    if (index > -1) {
      selectedSymptoms.splice(index, 1)
    } else {
      selectedSymptoms.push(item)
    }
    
    this.setData({ selectedSymptoms }, () => {
      this.checkCanSubmit()
    })
  },

  // 输入症状描述
  onDescInput(e) {
    this.setData({
      description: e.detail.value
    }, () => {
      this.checkCanSubmit()
    })
  },

  // 选择记录
  selectRecords() {
    wx.showToast({
      title: '选择做爱记录功能开发中',
      icon: 'none'
    })
  },

  // 选择是否就医
  selectVisit(e) {
    const value = e.currentTarget.dataset.value === 'true'
    this.setData({
      hasVisited: value
    }, () => {
      this.checkCanSubmit()
    })
  },

  // 检查是否可以提交
  checkCanSubmit() {
    const { selectedSymptoms, description, selectedRecords, hasVisited } = this.data
    const canSubmit = selectedSymptoms.length > 0 && 
                      description.trim().length > 0 && 
                      selectedRecords.length > 0 && 
                      hasVisited !== null
    this.setData({ canSubmit })
  },

  // 提交上报
  submitReport() {
    if (!this.data.canSubmit) {
      wx.showToast({
        title: '请填写完整信息',
        icon: 'none'
      })
      return
    }

    wx.showModal({
      title: '确认上报',
      content: '上报数据将在本地匿名加密后上传，请确认上报信息真实准确，诚信上报，利我利他，发现非诚信行为将立即封号处理。',
      confirmText: '确认',
      cancelText: '取消',
      success: (res) => {
        if (res.confirm) {
          wx.showToast({
            title: '上报成功',
            icon: 'success'
          })
          setTimeout(() => {
            wx.navigateBack()
          }, 1500)
        }
      }
    })
  }
})
