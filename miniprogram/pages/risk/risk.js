// pages/risk/risk.js
const app = getApp()

Page({
  data: {
    isSubscribed: true, // 默认已订阅，用于测试
    riskStatus: 'safe', // safe, warning, danger
    riskIcon: '✅',
    riskText: '当前无风险暴露',
    canQuery: false,
    queryTip: '',
    safeDays: 0,
    unsyncedCount: 0,
    suspectedCount: 2,
    confirmedCount: 4,
    recommendedTestDate: '',
    suspectedList: [
      { date: '2026.12.12 - 01.23', source: '疑似上报' },
      { date: '2026.12.12 - 01.23', source: '疑似上报' }
    ],
    confirmedList: [
      { date: '2026.12.12 - 01.23', source: '确诊上报' },
      { date: '2026.12.12 - 01.23', source: '确诊上报' },
      { date: '2026.12.12 - 01.23', source: '确诊上报' },
      { date: '2026.12.12 - 01.23', source: '确诊上报' }
    ],
    // 菜单相关
    showAddMenu: false,
    showTimer: false
  },

  onLoad() {
    this.checkSubscription()
    this.checkRiskStatus()
    this.calculateSafeDays()
    this.calculateUnsyncedCount()
  },

  onShow() {
    this.checkCanQuery()
    this.calculateSafeDays()
    this.calculateUnsyncedCount()
    // 设置tabBar选中状态
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({
        selected: 1
      })
    }
  },

  // 检查订阅状态
  checkSubscription() {
    const isSubscribed = wx.getStorageSync('isSubscribed') || false
    this.setData({ isSubscribed })
  },

  // 检查风险状态
  checkRiskStatus() {
    // 从本地存储或服务器获取风险状态
    const riskStatus = wx.getStorageSync('riskStatus') || 'safe'
    let riskIcon = '✅'
    let riskText = '当前无风险暴露'

    if (riskStatus === 'warning') {
      riskIcon = '⚠️'
      riskText = '您有疑似风险暴露，建议检测'
    } else if (riskStatus === 'danger') {
      riskIcon = '🚨'
      riskText = '您有确认风险暴露，请立即检测'
    }

    this.setData({
      riskStatus,
      riskIcon,
      riskText
    })
  },

  // 检查是否可以查询
  checkCanQuery() {
    const records = wx.getStorageSync('records') || []
    const sexRecords = records.filter(r => r.type === 'sex')
    const socialInfo = wx.getStorageSync('socialInfo') || {}

    if (sexRecords.length === 0) {
      this.setData({
        canQuery: false,
        queryTip: '你还没有爱爱记录哟，先去添加吧，小提示，自慰数据不会上传哈'
      })
      return
    }

    const hasSocialInfo = socialInfo.phone || socialInfo.wechat || socialInfo.weibo ||
                         socialInfo.momo || socialInfo.tantan || socialInfo.facebook ||
                         socialInfo.x || socialInfo.tiktok || socialInfo.telegram || socialInfo.instagram

    if (!hasSocialInfo) {
      this.setData({
        canQuery: false,
        queryTip: '你的社交信息未设置，请至少填写一项用于健康链路查询'
      })
      return
    }

    this.setData({
      canQuery: true,
      queryTip: ''
    })
  },

  // 月付订阅
  subscribeMonthly() {
    this.processSubscription('monthly')
  },

  // 年付订阅
  subscribeYearly() {
    this.processSubscription('yearly')
  },

  // 处理订阅
  processSubscription(type) {
    // 检查是否登录
    const token = wx.getStorageSync('token')
    if (!token) {
      wx.navigateTo({
        url: '/pages/auth/login'
      })
      return
    }

    // 模拟支付流程
    wx.showModal({
      title: '确认订阅',
      content: type === 'monthly' ? '月付会员 ¥16.8/月' : '年付会员 ¥178/年',
      success: (res) => {
        if (res.confirm) {
          // 模拟支付成功
          wx.setStorageSync('isSubscribed', true)
          wx.setStorageSync('subscriptionType', type)
          wx.setStorageSync('subscriptionTime', new Date().toISOString())

          this.setData({ isSubscribed: true })

          wx.showToast({
            title: '订阅成功',
            icon: 'success'
          })
        }
      }
    })
  },

  // 跳转到通知列表
  goToNotifications() {
    wx.navigateTo({
      url: '/pages/risk/notifications/notifications'
    })
  },

  // 开始查询
  startQuery() {
    if (!this.data.canQuery) {
      if (this.data.queryTip.includes('社交信息')) {
        wx.navigateTo({
          url: '/pages/settings/profile/profile'
        })
      } else {
        wx.switchTab({
          url: '/pages/index/index'
        })
      }
      return
    }

    wx.showLoading({ title: '查询中...' })

    // 模拟查询过程
    setTimeout(() => {
      wx.hideLoading()

      // 模拟查询结果
      wx.showModal({
        title: '查询完成',
        content: '已完成链路分析，当前无风险暴露',
        showCancel: false
      })

      // 更新查询时间
      wx.setStorageSync('lastQueryTime', new Date().toISOString())
    }, 2000)
  },

  // 疑似上报
  reportSuspected() {
    wx.navigateTo({
      url: '/pages/risk/report-suspected/report-suspected'
    })
  },

  // 确诊上报
  reportConfirmed() {
    wx.navigateTo({
      url: '/pages/risk/report-confirmed/report-confirmed'
    })
  },

  // 同步到云端
  syncToCloud() {
    const records = wx.getStorageSync('records') || []
    const sexRecords = records.filter(r => r.type === 'sex' && !r.synced)

    if (sexRecords.length === 0) {
      wx.showToast({
        title: '没有需要同步的记录',
        icon: 'none'
      })
      return
    }

    wx.showModal({
      title: '同步确认',
      content: `有 ${sexRecords.length} 条爱爱记录待同步，是否立即同步？`,
      success: (res) => {
        if (res.confirm) {
          wx.showLoading({ title: '同步中...' })

          // 模拟同步过程
          setTimeout(() => {
            // 标记已同步
            const updatedRecords = records.map(r => {
              if (r.type === 'sex' && !r.synced) {
                return { ...r, synced: true }
              }
              return r
            })
            wx.setStorageSync('records', updatedRecords)

            wx.hideLoading()
            wx.showToast({
              title: '同步成功',
              icon: 'success'
            })
          }, 1500)
        }
      }
    })
  },

  // 管理云端记录
  manageCloudRecords() {
    wx.navigateTo({
      url: '/pages/risk/cloud-records/cloud-records'
    })
  },

  // 计算安全天数
  calculateSafeDays() {
    const lastRiskDate = wx.getStorageSync('lastRiskDate')
    let safeDays = 0
    
    if (lastRiskDate) {
      const lastDate = new Date(lastRiskDate)
      const now = new Date()
      const diffTime = Math.abs(now - lastDate)
      safeDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
    } else {
      // 如果没有风险记录，从第一次记录开始计算
      const records = wx.getStorageSync('records') || []
      if (records.length > 0) {
        const firstRecord = records.sort((a, b) => new Date(a.record_time) - new Date(b.record_time))[0]
        const firstDate = new Date(firstRecord.record_time)
        const now = new Date()
        const diffTime = Math.abs(now - firstDate)
        safeDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
      }
    }
    
    this.setData({ safeDays })
  },

  // 计算未同步记录数
  calculateUnsyncedCount() {
    const records = wx.getStorageSync('records') || []
    const unsyncedCount = records.filter(r => r.type === 'sex' && !r.synced).length
    this.setData({ unsyncedCount })
  },

  // 查找附近医院
  findHospital() {
    wx.showModal({
      title: '查找医院',
      content: '将打开地图查找附近的性病专科医院',
      success: (res) => {
        if (res.confirm) {
          wx.openLocation({
            latitude: 0,
            longitude: 0,
            name: '附近医院',
            address: '请搜索性病专科医院'
          })
        }
      }
    })
  },

  // 在线咨询医生
  contactDoctor() {
    wx.showToast({
      title: '功能开发中',
      icon: 'none'
    })
  },

  // 关闭风险跟踪
  closeRiskTracking() {
    wx.showModal({
      title: '关闭风险跟踪',
      content: '关闭后将不再接收风险提醒，确定要关闭吗？',
      success: (res) => {
        if (res.confirm) {
          wx.setStorageSync('riskTrackingEnabled', false)
          wx.showToast({
            title: '已关闭风险跟踪',
            icon: 'success'
          })
        }
      }
    })
  },

  // 管理上报信息
  manageReportInfo() {
    wx.navigateTo({
      url: '/pages/risk/manage-reports/manage-reports'
    })
  },

  // 跳转到订阅页面
  goToSubscribe() {
    wx.navigateTo({
      url: '/pages/risk/subscribe/subscribe'
    })
  },

  // 提交风险反馈
  submitRiskFeedback() {
    wx.navigateTo({
      url: '/pages/risk/risk-feedback/risk-feedback'
    })
  },

  // 了解加密机制
  learnEncryption() {
    wx.navigateTo({
      url: '/pages/risk/encryption-info/encryption-info'
    })
  },

  // ==================== 底部菜单相关方法 ====================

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

  // 切换Tab
  switchTab(e) {
    const { tab } = e.currentTarget.dataset
    if (tab === 'home') {
      wx.navigateTo({
        url: '/pages/index/index'
      })
    } else if (tab === 'friends') {
      wx.showToast({
        title: '好友功能开发中',
        icon: 'none'
      })
    }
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

  // 添加经期记录
  addPeriodRecord() {
    this.hideAddMenu()
    wx.showToast({
      title: '经期功能开发中',
      icon: 'none'
    })
  },

  // 疑似感染上报
  reportSuspected() {
    wx.navigateTo({
      url: '/pages/risk/report-suspected/report-suspected'
    })
  },

  // 确诊感染上报
  reportConfirmed() {
    wx.navigateTo({
      url: '/pages/risk/report-confirmed/report-confirmed'
    })
  }
})
