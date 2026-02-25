Page({
  data: {
    symptoms: [
      { name: '艾滋病', hasStage: true },
      { name: '梅毒', hasStage: true },
      { name: '淋病', hasStage: false },
      { name: '尖锐湿疣', hasStage: false },
      { name: '生殖器疱疹', hasStage: false },
      { name: '滴虫病', hasStage: false },
      { name: '其它', hasStage: false, isOther: true }
    ],
    selectedSymptoms: [],
    showStage: false,
    stageTitle: '',
    stages: [],
    selectedStage: '',
    showOtherInput: false,
    otherSymptom: '',
    confirmDate: '',
    selectedRecords: [],
    medicalImages: [],
    canSubmit: false
  },

  onLoad() {
    this.checkCanSubmit()
  },

  // 选择症状
  selectSymptom(e) {
    const { item } = e.currentTarget.dataset
    const { selectedSymptoms, symptoms } = this.data
    const symptomData = symptoms.find(s => s.name === item)
    const index = selectedSymptoms.indexOf(item)

    if (index > -1) {
      selectedSymptoms.splice(index, 1)
    } else {
      selectedSymptoms.push(item)
    }

    // 检查是否需要显示分期选项
    const hasAidsOrSyphilis = selectedSymptoms.includes('艾滋病') || selectedSymptoms.includes('梅毒')
    const isOther = item === '其它'

    this.setData({
      selectedSymptoms,
      showStage: hasAidsOrSyphilis,
      stageTitle: selectedSymptoms.includes('艾滋病') ? '艾滋病分期' : '梅毒分期',
      stages: selectedSymptoms.includes('艾滋病')
        ? ['急性期', '无症状期', '艾滋病期']
        : ['一期', '二期', '三期', '潜伏期'],
      showOtherInput: isOther && selectedSymptoms.includes('其它'),
      selectedStage: hasAidsOrSyphilis ? this.data.selectedStage : ''
    }, () => {
      this.checkCanSubmit()
    })
  },

  // 选择分期
  selectStage(e) {
    const { item } = e.currentTarget.dataset
    this.setData({
      selectedStage: item
    }, () => {
      this.checkCanSubmit()
    })
  },

  // 输入其它症状
  onOtherInput(e) {
    this.setData({
      otherSymptom: e.detail.value
    }, () => {
      this.checkCanSubmit()
    })
  },

  // 选择日期
  onDateChange(e) {
    this.setData({
      confirmDate: e.detail.value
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

  // 选择图片
  chooseImage() {
    wx.chooseMedia({
      count: 9 - this.data.medicalImages.length,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const newImages = res.tempFiles.map(file => file.tempFilePath)
        this.setData({
          medicalImages: [...this.data.medicalImages, ...newImages]
        })
      }
    })
  },

  // 删除图片
  deleteImage(e) {
    const { index } = e.currentTarget.dataset
    const { medicalImages } = this.data
    medicalImages.splice(index, 1)
    this.setData({ medicalImages })
  },

  // 检查是否可以提交
  checkCanSubmit() {
    const { selectedSymptoms, selectedStage, showStage, otherSymptom, showOtherInput, confirmDate, selectedRecords } = this.data

    let canSubmit = selectedSymptoms.length > 0 &&
      confirmDate &&
      selectedRecords.length > 0

    // 如果需要分期，必须选择分期
    if (showStage && !selectedStage) {
      canSubmit = false
    }

    // 如果选择了其它，必须输入具体症状
    if (showOtherInput && !otherSymptom.trim()) {
      canSubmit = false
    }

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
