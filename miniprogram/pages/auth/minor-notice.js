Page({
  data: {

  },

  onLoad() {
    // 检查是否已登录
    const token = wx.getStorageSync('token')
    if (token) {
      // 已登录，直接跳转到首页（tabBar页面使用switchTab）
      wx.switchTab({
        url: '/pages/index/index'
      })
      return
    }

    // 检查是否已完成年龄验证
    const ageVerified = wx.getStorageSync('ageVerified')
    if (!ageVerified) {
      // 未完成年龄验证，跳转到年龄验证页
      wx.redirectTo({
        url: '/pages/auth/age-check'
      })
      return
    }

    // 检查是否已成年
    const isAdult = wx.getStorageSync('isAdult')
    if (isAdult) {
      // 已成年，跳转到性别选择页
      wx.redirectTo({
        url: '/pages/auth/gender-select'
      })
      return
    }
  },

  // 关闭应用
  onCloseApp() {
    // 退出小程序
    wx.exitMiniProgram()
  }
})
