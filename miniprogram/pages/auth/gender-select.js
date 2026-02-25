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

    // 检查是否已选择性别
    const userGender = wx.getStorageSync('userGender')
    if (userGender) {
      // 已选择，跳转到登录页
      wx.redirectTo({
        url: '/pages/auth/login'
      })
    }
  },

  // 选择男性
  onSelectMale() {
    // 保存性别
    wx.setStorageSync('userGender', 'male')

    // 跳转到登录页
    wx.navigateTo({
      url: '/pages/auth/login'
    })
  },

  // 选择女性
  onSelectFemale() {
    // 保存性别
    wx.setStorageSync('userGender', 'female')

    // 跳转到登录页
    wx.navigateTo({
      url: '/pages/auth/login'
    })
  }
})
