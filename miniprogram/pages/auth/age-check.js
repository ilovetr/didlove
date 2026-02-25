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
    if (ageVerified) {
      // 已验证，跳转到性别选择页
      wx.redirectTo({
        url: '/pages/auth/gender-select'
      })
    }
  },

  // 点击"是" - 已满18岁
  onYes() {
    // 保存验证状态
    wx.setStorageSync('ageVerified', true)
    wx.setStorageSync('isAdult', true)

    // 跳转到性别选择页
    wx.navigateTo({
      url: '/pages/auth/gender-select'
    })
  },

  // 点击"否" - 未满18岁
  onNo() {
    // 保存验证状态
    wx.setStorageSync('ageVerified', true)
    wx.setStorageSync('isAdult', false)

    // 跳转到未成年提示页
    wx.navigateTo({
      url: '/pages/auth/minor-notice'
    })
  }
})
