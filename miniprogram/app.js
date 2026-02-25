App({
  globalData: {
    userInfo: null,
    token: null,
    baseUrl: 'http://localhost:8080/api/v1'
  },

  onLaunch() {
    // 检查登录状态
    const token = wx.getStorageSync('token')
    if (token) {
      this.globalData.token = token
      this.getUserInfo()
    }
  },

  // 获取用户信息
  getUserInfo() {
    wx.request({
      url: `${this.globalData.baseUrl}/users/profile`,
      header: {
        'Authorization': `Bearer ${this.globalData.token}`
      },
      success: (res) => {
        if (res.data.code === 200) {
          this.globalData.userInfo = res.data.data
        }
      }
    })
  },

  // 微信登录
  wxLogin(callback) {
    wx.login({
      success: (res) => {
        if (res.code) {
          wx.request({
            url: `${this.globalData.baseUrl}/users/wechat-login`,
            method: 'POST',
            data: {
              code: res.code,
              gender: 'male' // 默认性别，实际应从用户选择获取
            },
            success: (loginRes) => {
              if (loginRes.data.code === 200) {
                const { token, user } = loginRes.data.data
                this.globalData.token = token
                this.globalData.userInfo = user
                wx.setStorageSync('token', token)
                callback && callback(true)
              } else {
                callback && callback(false)
              }
            },
            fail: () => {
              callback && callback(false)
            }
          })
        }
      }
    })
  }
})
