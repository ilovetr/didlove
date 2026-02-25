const app = getApp()

Page({
  data: {
    userInfo: null,
    statistics: {
      totalRecords: 0,
      totalPartners: 0
    },
    hasSubscription: false,
    subscriptionInfo: null
  },

  onLoad() {
    this.loadUserInfo()
  },

  onShow() {
    if (app.globalData.token) {
      this.loadUserInfo()
      this.loadStatistics()
    }
  },

  // 加载用户信息
  loadUserInfo() {
    this.setData({
      userInfo: app.globalData.userInfo
    })
  },

  // 加载统计数据
  loadStatistics() {
    // 获取记录统计
    wx.request({
      url: `${app.globalData.baseUrl}/records/statistics`,
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.data.code === 200) {
          const stats = res.data.data
          this.setData({
            'statistics.totalRecords': (stats.sex_count || 0) + (stats.masturbation_count || 0)
          })
        }
      }
    })

    // 获取伴侣数量
    wx.request({
      url: `${app.globalData.baseUrl}/partners`,
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.data.code === 200) {
          this.setData({
            'statistics.totalPartners': res.data.data.length
          })
        }
      }
    })
  },

  // 编辑资料
  editProfile() {
    wx.navigateTo({
      url: '/pages/profile/edit'
    })
  },

  // 订阅管理
  manageSubscription() {
    wx.navigateTo({
      url: '/pages/profile/subscription'
    })
  },

  // 应用锁设置
  appLockSettings() {
    wx.navigateTo({
      url: '/pages/settings/applock'
    })
  },

  // 隐私设置
  privacySettings() {
    wx.navigateTo({
      url: '/pages/settings/privacy'
    })
  },

  // 数据备份
  backupData() {
    wx.showModal({
      title: '数据备份',
      content: '备份功能开发中，敬请期待',
      showCancel: false
    })
  },

  // 帮助与反馈
  helpAndFeedback() {
    wx.navigateTo({
      url: '/pages/settings/help'
    })
  },

  // 关于我们
  aboutUs() {
    wx.navigateTo({
      url: '/pages/settings/about'
    })
  },

  // 退出登录
  logout() {
    wx.showModal({
      title: '确认退出',
      content: '确定要退出登录吗？',
      confirmColor: '#FF6B9D',
      success: (res) => {
        if (res.confirm) {
          // 清除本地存储
          wx.removeStorageSync('token')
          app.globalData.token = null
          app.globalData.userInfo = null

          wx.showToast({
            title: '已退出登录',
            icon: 'success'
          })

          // 重新加载页面
          this.setData({
            userInfo: null,
            statistics: { totalRecords: 0, totalPartners: 0 }
          })
        }
      }
    })
  }
})
