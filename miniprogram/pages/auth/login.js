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
    if (!userGender) {
      // 未选择性别，跳转到性别选择页
      wx.redirectTo({
        url: '/pages/auth/gender-select'
      })
      return
    }
  },

  // 微信登录
  onWechatLogin() {
    wx.showLoading({ title: '登录中...' })

    // 模拟登录成功
    setTimeout(() => {
      wx.hideLoading()

      // 保存登录状态
      wx.setStorageSync('token', 'mock_token_' + Date.now())

      wx.showToast({
        title: '登录成功',
        icon: 'success'
      })

      // 跳转到首页（tabBar页面使用switchTab）
      setTimeout(() => {
        wx.switchTab({
          url: '/pages/index/index'
        })
      }, 1500)
    }, 1000)
  },

  // 查看用户协议
  onViewAgreement() {
    wx.showModal({
      title: '用户协议',
      content: '这里是用户协议内容...',
      showCancel: false
    })
  },

  // 查看隐私政策
  onViewPrivacy() {
    wx.showModal({
      title: '隐私政策',
      content: '这里是隐私政策内容...',
      showCancel: false
    })
  }
})
