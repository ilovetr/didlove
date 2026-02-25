// pages/settings/settings.js
const app = getApp()

Page({
  data: {
    userName: '',
    userId: '',
    userAvatar: '',
    partnerCount: 0,
    appLockEnabled: false,
    embarrassmentEnabled: false,
    inAppNotification: true,
    systemPush: false,
    cacheSize: '0KB',
    version: '1.0.0'
  },

  onLoad() {
    this.loadUserInfo()
    this.loadSettings()
    this.calculateCacheSize()
  },

  onShow() {
    this.loadUserInfo()
    this.loadSettings()
  },

  // 加载用户信息
  loadUserInfo() {
    const userInfo = wx.getStorageSync('userInfo') || {}
    const partners = wx.getStorageSync('partners') || []

    // 生成用户ID（如果没有）
    let userId = wx.getStorageSync('userId')
    if (!userId) {
      userId = this.generateUserId()
      wx.setStorageSync('userId', userId)
    }

    // 生成默认昵称
    let userName = userInfo.nickname
    if (!userName) {
      userName = this.generateDefaultNickname()
      userInfo.nickname = userName
      wx.setStorageSync('userInfo', userInfo)
    }

    // 获取头像首字母
    const userAvatar = userName.charAt(0).toUpperCase()

    this.setData({
      userName,
      userId,
      userAvatar,
      partnerCount: partners.length
    })
  },

  // 生成用户ID
  generateUserId() {
    const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789'
    let id = ''
    for (let i = 0; i < 8; i++) {
      id += chars.charAt(Math.floor(Math.random() * chars.length))
    }
    return id
  },

  // 生成默认昵称
  generateDefaultNickname() {
    const adjectives = ['甜蜜', '浪漫', '温柔', '热情', '可爱', '迷人']
    const nouns = ['小熊', '猫咪', '兔兔', '狗狗', '星星', '月亮']
    const adj = adjectives[Math.floor(Math.random() * adjectives.length)]
    const noun = nouns[Math.floor(Math.random() * nouns.length)]
    const num = Math.floor(Math.random() * 999) + 1
    return `${adj}${noun}${num}`
  },

  // 加载设置
  loadSettings() {
    const settings = wx.getStorageSync('settings') || {}

    this.setData({
      appLockEnabled: settings.appLockEnabled || false,
      embarrassmentEnabled: settings.embarrassmentEnabled || false,
      inAppNotification: settings.inAppNotification !== false,
      systemPush: settings.systemPush || false
    })
  },

  // 计算缓存大小
  calculateCacheSize() {
    try {
      const keys = wx.getStorageInfoSync().keys
      let size = 0

      keys.forEach(key => {
        const value = wx.getStorageSync(key)
        size += JSON.stringify(value).length
      })

      // 转换为可读格式
      let sizeText = ''
      if (size < 1024) {
        sizeText = size + 'B'
      } else if (size < 1024 * 1024) {
        sizeText = (size / 1024).toFixed(1) + 'KB'
      } else {
        sizeText = (size / 1024 / 1024).toFixed(1) + 'MB'
      }

      this.setData({ cacheSize: sizeText })
    } catch (e) {
      this.setData({ cacheSize: '未知' })
    }
  },

  // 编辑个人资料
  editProfile() {
    wx.navigateTo({
      url: '/pages/settings/profile/profile'
    })
  },

  // 跳转到个人资料
  goToProfile() {
    wx.navigateTo({
      url: '/pages/settings/profile/profile'
    })
  },

  // 跳转到伴侣管理
  goToPartners() {
    wx.navigateTo({
      url: '/pages/settings/partners/partners'
    })
  },

  // 跳转到常用地点
  goToLocations() {
    wx.navigateTo({
      url: '/pages/settings/locations/locations'
    })
  },

  // 切换应用锁
  toggleAppLock(e) {
    const enabled = e.detail.value

    if (enabled) {
      // 开启应用锁，跳转到设置密码页面
      wx.navigateTo({
        url: '/pages/settings/app-lock/app-lock'
      })
    } else {
      // 关闭应用锁
      wx.showModal({
        title: '关闭应用锁',
        content: '关闭后每次启动应用将不再需要验证密码，确定关闭吗？',
        success: (res) => {
          if (res.confirm) {
            const settings = wx.getStorageSync('settings') || {}
            settings.appLockEnabled = false
            wx.setStorageSync('settings', settings)
            wx.removeStorageSync('appLockPassword')

            this.setData({ appLockEnabled: false })

            wx.showToast({
              title: '已关闭应用锁',
              icon: 'success'
            })
          } else {
            // 用户取消，恢复开关状态
            this.setData({ appLockEnabled: true })
          }
        }
      })
    }
  },

  // 跳转到防尴尬模式
  goToEmbarrassment() {
    wx.navigateTo({
      url: '/pages/settings/embarrassment/embarrassment'
    })
  },

  // 修改密码
  changePassword() {
    const hasPassword = wx.getStorageSync('appLockPassword')

    if (hasPassword) {
      // 已设置密码，先验证旧密码
      wx.navigateTo({
        url: '/pages/settings/change-password/change-password'
      })
    } else {
      // 未设置密码，直接设置
      wx.navigateTo({
        url: '/pages/settings/set-password/set-password'
      })
    }
  },

  // 切换应用内通知
  toggleInAppNotification(e) {
    const enabled = e.detail.value
    const settings = wx.getStorageSync('settings') || {}
    settings.inAppNotification = enabled
    wx.setStorageSync('settings', settings)

    this.setData({ inAppNotification: enabled })
  },

  // 切换系统推送
  toggleSystemPush(e) {
    const enabled = e.detail.value

    if (enabled) {
      // 请求推送权限
      wx.requestSubscribeMessage({
        tmplIds: ['RISK_ALERT_TEMPLATE_ID'],
        success: (res) => {
          const settings = wx.getStorageSync('settings') || {}
          settings.systemPush = true
          wx.setStorageSync('settings', settings)
          this.setData({ systemPush: true })
        },
        fail: () => {
          wx.showToast({
            title: '请授权推送权限',
            icon: 'none'
          })
          this.setData({ systemPush: false })
        }
      })
    } else {
      const settings = wx.getStorageSync('settings') || {}
      settings.systemPush = false
      wx.setStorageSync('settings', settings)
      this.setData({ systemPush: false })
    }
  },

  // 清除缓存
  clearCache() {
    wx.showModal({
      title: '清除缓存',
      content: '确定要清除所有缓存数据吗？这不会删除您的记录。',
      success: (res) => {
        if (res.confirm) {
          wx.showLoading({ title: '清除中...' })

          // 保留关键数据，清除其他缓存
          const records = wx.getStorageSync('records')
          const partners = wx.getStorageSync('partners')
          const userInfo = wx.getStorageSync('userInfo')
          const settings = wx.getStorageSync('settings')
          const token = wx.getStorageSync('token')

          wx.clearStorageSync()

          // 恢复关键数据
          if (records) wx.setStorageSync('records', records)
          if (partners) wx.setStorageSync('partners', partners)
          if (userInfo) wx.setStorageSync('userInfo', userInfo)
          if (settings) wx.setStorageSync('settings', settings)
          if (token) wx.setStorageSync('token', token)

          wx.hideLoading()

          this.calculateCacheSize()

          wx.showToast({
            title: '清除成功',
            icon: 'success'
          })
        }
      }
    })
  },

  // 关于我们
  aboutUs() {
    wx.navigateTo({
      url: '/pages/settings/about/about'
    })
  },

  // 退出登录
  logout() {
    wx.showModal({
      title: '退出登录',
      content: '确定要退出登录吗？',
      success: (res) => {
        if (res.confirm) {
          // 清除登录状态
          wx.removeStorageSync('token')
          wx.removeStorageSync('userInfo')

          wx.showToast({
            title: '已退出登录',
            icon: 'success'
          })

          // 跳转到登录页
          setTimeout(() => {
            wx.redirectTo({
              url: '/pages/auth/login'
            })
          }, 1500)
        }
      }
    })
  }
})
