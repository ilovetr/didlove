const app = getApp()

Page({
  data: {
    // 表单数据
    recordTime: '',
    partnerId: '',
    partnerName: '',
    duration: 30,
    protection: '', // condom, pill, none
    ejaculationCount: '', // 0, 1, 2, 3, 3+
    ejaculationPosition: [], // vagina, oral, external, anal
    score: 0,
    locations: [],
    positions: [],
    initiators: [],
    toys: [],
    photos: [],

    // 时间选择器
    timeRange: [[], [], [], [], []],
    timeIndex: [0, 0, 0, 0, 0],

    // 选项数据
    partners: [],
    partnerOptions: [], // 伴侣选择器选项
    selectedPartners: [], // 已选伴侣列表
    partnerPickerList: [], // picker 弹窗中的伴侣列表
    showPartnerPicker: false, // 是否显示伴侣选择器弹窗
    protectionOptions: [
      { value: 'condom', label: '安全套', icon: '🛡️' },
      { value: 'pill', label: '药物', icon: '💊' },
      { value: 'none', label: '无保护', icon: '⚠️' }
    ],
    ejaculationOptions: [
      { value: '0', label: '无' },
      { value: '1', label: '1次' },
      { value: '2', label: '2次' },
      { value: '3', label: '3次' },
      { value: '3+', label: '3次以上' }
    ],
    positionOptions: [
      { value: 'vagina', label: '阴道', selected: false },
      { value: 'oral', label: '口腔', selected: false },
      { value: 'external', label: '体外', selected: false },
      { value: 'anal', label: '肛门', selected: false }
    ],
    locationOptions: [
      { value: 'bedroom', label: '卧室', selected: false, icon: '🛏️' },
      { value: 'living', label: '客厅', selected: false, icon: '🛋️' },
      { value: 'bathroom', label: '浴室', selected: false, icon: '🚿' },
      { value: 'hotel', label: '酒店', selected: false, icon: '🏨' },
      { value: 'outdoor', label: '户外', selected: false, icon: '🌳' },
      { value: 'car', label: '车内', selected: false, icon: '🚗' },
      { value: 'corridor', label: '楼道', selected: false, icon: '🚪' }
    ],
    poseOptions: [
      { value: 'kiss', label: '舌吻', selected: false, icon: '💋' },
      { value: 'lick', label: '舔乳', selected: false, icon: '👅' },
      { value: 'blowjob', label: '口交', selected: false, icon: '👄' },
      { value: 'missionary', label: '传教士式', selected: false, icon: '🙏' },
      { value: 'cowgirl', label: '女上位', selected: false, icon: '🤠' },
      { value: 'doggy', label: '后入式', selected: false, icon: '🐕' },
      { value: 'spoon', label: '侧卧位', selected: false, icon: '🥄' },
      { value: 'sit', label: '坐姿', selected: false, icon: '🪑' }
    ],
    toyOptions: [
      { value: 'lingerie', label: '情趣内衣', selected: false, icon: '👙' },
      { value: 'female_toy', label: '女用自慰器', selected: false, icon: '🔮' },
      { value: 'male_toy', label: '男用自慰器', selected: false, icon: '🔌' },
      { value: 'ring', label: '震动环', selected: false, icon: '💍' },
      { value: 'candle', label: '蜡烛', selected: false, icon: '🕯️' },
      { value: 'whip', label: '皮鞭', selected: false, icon: '👋' },
      { value: 'rope', label: '绳索', selected: false, icon: '🪢' }
    ],

    // 发起者选项
    initiatorOptions: [
      { value: 'me', label: '我', selected: false }
    ],

    starList: [1, 2, 3, 4, 5],

    isSubmitting: false
  },

  onLoad(options) {
    // 初始化时间
    this.initRecordTime()
    // 加载伴侣列表
    this.loadPartners()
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
    // 筛选爱爱记录并按时间倒序排列
    const sexRecords = records
      .filter(r => r.type === 'sex')
      .sort((a, b) => new Date(b.record_time) - new Date(a.record_time))
    
    if (sexRecords.length > 0) {
      const lastRecord = sexRecords[0]
      
      // 更新选项选中状态
      const protectionOptions = this.data.protectionOptions.map(item => ({
        ...item,
        selected: item.value === lastRecord.protection
      }))
      
      const positionOptions = this.data.positionOptions.map(item => ({
        ...item,
        selected: lastRecord.ejaculation_position && lastRecord.ejaculation_position.includes(item.value)
      }))
      
      const locationOptions = this.data.locationOptions.map(item => ({
        ...item,
        selected: lastRecord.locations && lastRecord.locations.includes(item.value)
      }))
      
      const poseOptions = this.data.poseOptions.map(item => ({
        ...item,
        selected: lastRecord.positions && lastRecord.positions.includes(item.value)
      }))
      
      const toyOptions = this.data.toyOptions.map(item => ({
        ...item,
        selected: lastRecord.toys && lastRecord.toys.includes(item.value)
      }))
      
      // 更新发起者选项
      const initiatorOptions = this.data.initiatorOptions.map(item => ({
        ...item,
        selected: lastRecord.initiators && lastRecord.initiators.includes(item.value)
      }))
      
      this.setData({
        duration: lastRecord.duration || 30,
        protection: lastRecord.protection || '',
        ejaculationCount: lastRecord.ejaculation_count || '',
        ejaculationPosition: lastRecord.ejaculation_position || [],
        score: lastRecord.score || 0,
        locations: lastRecord.locations || [],
        positions: lastRecord.positions || [],
        initiators: lastRecord.initiators || [],
        toys: lastRecord.toys || [],
        protectionOptions,
        positionOptions,
        locationOptions,
        poseOptions,
        toyOptions,
        initiatorOptions
      })
    }
  },

  // 初始化记录时间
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

  // 格式化日期时间
  formatDateTime(date) {
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    const hours = String(date.getHours()).padStart(2, '0')
    const minutes = String(date.getMinutes()).padStart(2, '0')
    return `${year}-${month}-${day} ${hours}:${minutes}`
  },

  // 加载伴侣列表（从本地存储读取，如果没有则创建默认伴侣）
  loadPartners() {
    let partners = wx.getStorageSync('partners') || []

    // 如果没有伴侣，根据用户性别创建默认伴侣
    if (partners.length === 0) {
      const userGender = wx.getStorageSync('userGender')
      const defaultPartner = {
        id: Date.now().toString(),
        name: userGender === 'male' ? '老婆' : '老公',
        gender: userGender === 'male' ? 'female' : 'male',
        avatar: '',
        phone: '',
        wechat_id: '',
        weibo_id: '',
        created_at: new Date().toISOString(),
        isDefault: true
      }
      partners = [defaultPartner]
      wx.setStorageSync('partners', partners)
    }

    // 创建伴侣选择器选项
    const partnerOptions = partners.map(p => ({
      ...p,
      selected: p.isDefault || false
    }))

    // 创建 picker 弹窗中的伴侣列表
    const partnerPickerList = partners.map(p => ({
      ...p,
      selected: p.isDefault || false
    }))

    // 更新发起者选项
    const initiatorOptions = [
      { value: 'me', label: '我', selected: false },
      ...partners.map(p => ({ value: p.id, label: p.name, selected: false }))
    ]

    // 获取已选伴侣（默认选中的）
    const selectedPartners = partnerOptions.filter(p => p.selected)

    this.setData({
      partners: partners,
      partnerOptions: partnerOptions,
      selectedPartners: selectedPartners,
      partnerPickerList: partnerPickerList,
      initiatorOptions: initiatorOptions,
      // 设置默认伴侣ID（第一个选中的）
      partnerId: selectedPartners.length > 0 ? selectedPartners[0].id : ''
    })
  },

  // 选择时间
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

  // 打开伴侣选择器弹窗
  onOpenPartnerPicker() {
    // 同步当前选中状态到 picker 列表
    const partnerPickerList = this.data.partnerPickerList.map(item => ({
      ...item,
      selected: this.data.selectedPartners.some(sp => sp.id === item.id)
    }))

    this.setData({
      showPartnerPicker: true,
      partnerPickerList: partnerPickerList
    })
  },

  // 关闭伴侣选择器弹窗
  onClosePartnerPicker() {
    this.setData({
      showPartnerPicker: false
    })
  },

  // 阻止事件冒泡
  onPickerContentTap(e) {
    // 阻止事件冒泡，防止点击内容区域关闭弹窗
  },

  // 在 picker 中选择伴侣
  onPickerPartnerSelect(e) {
    const partnerId = e.currentTarget.dataset.id

    // 更新 picker 列表中的选中状态
    const partnerPickerList = this.data.partnerPickerList.map(item => {
      if (item.id === partnerId) {
        return { ...item, selected: !item.selected }
      }
      return item
    })

    this.setData({
      partnerPickerList: partnerPickerList
    })
  },

  // 确认选择伴侣
  onConfirmPartnerPicker() {
    // 获取选中的伴侣
    const selectedPartners = this.data.partnerPickerList.filter(p => p.selected)

    // 更新伴侣选项的选中状态
    const partnerOptions = this.data.partnerOptions.map(item => ({
      ...item,
      selected: selectedPartners.some(sp => sp.id === item.id)
    }))

    this.setData({
      partnerOptions: partnerOptions,
      selectedPartners: selectedPartners,
      showPartnerPicker: false,
      // 设置 partnerId 为第一个选中的伴侣（用于兼容）
      partnerId: selectedPartners.length > 0 ? selectedPartners[0].id : ''
    })
  },

  // 添加伴侣
  onAddPartner() {
    wx.navigateTo({
      url: '/pages/partners/add/add'
    })
  },

  // 持续时间变化
  onDurationChange(e) {
    this.setData({
      duration: e.detail.value
    })
  },

  // 选择保护措施
  onProtectionSelect(e) {
    const value = e.currentTarget.dataset.value
    this.setData({
      protection: value
    })
  },

  // 选择射精次数
  onEjaculationCountSelect(e) {
    const value = e.currentTarget.dataset.value
    this.setData({
      ejaculationCount: value
    })
  },

  // 选择射精位置（多选）
  onEjaculationPositionSelect(e) {
    const value = e.currentTarget.dataset.value
    const positionOptions = this.data.positionOptions.map(item => {
      if (item.value === value) {
        item.selected = !item.selected
      }
      return item
    })

    const ejaculationPosition = positionOptions.filter(item => item.selected).map(item => item.value)

    this.setData({
      positionOptions: positionOptions,
      ejaculationPosition: ejaculationPosition
    })
  },

  // 选择评分
  onScoreSelect(e) {
    const score = parseInt(e.currentTarget.dataset.score)
    this.setData({
      score: score
    })
  },

  // 选择地点（多选）
  onLocationSelect(e) {
    const value = e.currentTarget.dataset.value
    const locationOptions = this.data.locationOptions.map(item => {
      if (item.value === value) {
        item.selected = !item.selected
      }
      return item
    })

    const locations = locationOptions.filter(item => item.selected).map(item => item.value)

    this.setData({
      locationOptions: locationOptions,
      locations: locations
    })
  },

  // 选择姿势（多选）
  onPoseSelect(e) {
    const value = e.currentTarget.dataset.value
    const poseOptions = this.data.poseOptions.map(item => {
      if (item.value === value) {
        item.selected = !item.selected
      }
      return item
    })

    const positions = poseOptions.filter(item => item.selected).map(item => item.value)

    this.setData({
      poseOptions: poseOptions,
      positions: positions
    })
  },

  // 选择发起者（多选）
  onInitiatorSelect(e) {
    const value = e.currentTarget.dataset.value

    // 更新发起者选项的选中状态
    const initiatorOptions = this.data.initiatorOptions.map(item => {
      if (item.value === value) {
        item.selected = !item.selected
      }
      return item
    })

    // 获取选中的发起者值列表
    const initiators = initiatorOptions.filter(item => item.selected).map(item => item.value)

    this.setData({
      initiatorOptions: initiatorOptions,
      initiators: initiators
    })
  },

  // 选择情趣道具（多选）
  onToySelect(e) {
    const value = e.currentTarget.dataset.value
    const toyOptions = this.data.toyOptions.map(item => {
      if (item.value === value) {
        item.selected = !item.selected
      }
      return item
    })

    const toys = toyOptions.filter(item => item.selected).map(item => item.value)

    this.setData({
      toyOptions: toyOptions,
      toys: toys
    })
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

  // 表单验证
  validateForm() {
    if (!this.data.partnerId) {
      wx.showToast({
        title: '请选择伴侣',
        icon: 'none'
      })
      return false
    }
    return true
  },

  // 保存记录
  onSave() {
    if (!this.validateForm()) {
      return
    }

    this.setData({ isSubmitting: true })

    const data = {
      record_time: this.data.recordTime,
      partner_ids: this.data.selectedPartners.map(p => p.id), // 多选伴侣ID列表
      partner_names: this.data.selectedPartners.map(p => p.name), // 多选伴侣名称列表
      duration: parseInt(this.data.duration),
      protection: this.data.protection,
      ejaculation_count: this.data.ejaculationCount,
      ejaculation_position: this.data.ejaculationPosition,
      score: this.data.score,
      locations: this.data.locations,
      positions: this.data.positions,
      initiators: this.data.initiators,
      toys: this.data.toys,
      photos: this.data.photos
    }

    // 保存到本地存储
    this.saveToLocalStorage(data, 'sex')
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
      url: `${app.globalData.baseUrl}/records/sex`,
      method: 'POST',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`,
        'Content-Type': 'application/json'
      },
      data: data,
      success: (res) => {
        if (res.data.code === 200) {
          wx.showToast({
            title: '保存成功',
            icon: 'success'
          })
          setTimeout(() => {
            wx.navigateBack()
          }, 1500)
        } else {
          wx.showToast({
            title: res.data.message || '保存失败',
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
        this.setData({ isSubmitting: false })
      }
    })
  },

  // 返回上一页
  goBack() {
    wx.navigateBack()
  }
})
