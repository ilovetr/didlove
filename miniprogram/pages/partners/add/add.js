const app = getApp()

Page({
  data: {
    name: '',
    gender: '',
    avatar: '',
    phone: '',
    wechatId: '',
    weiboId: '',
    isSubmitting: false
  },

  onLoad() {
    // 页面加载
  },

  // 名称输入
  onNameInput(e) {
    this.setData({ name: e.detail.value })
  },

  // 选择性别
  onGenderSelect(e) {
    const gender = e.currentTarget.dataset.gender
    this.setData({ gender })
  },

  // 选择头像
  onAvatarSelect() {
    wx.chooseImage({
      count: 1,
      sizeType: ['compressed'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        this.setData({
          avatar: res.tempFilePaths[0]
        })
      }
    })
  },

  // 手机号输入
  onPhoneInput(e) {
    this.setData({ phone: e.detail.value })
  },

  // 微信号输入
  onWechatInput(e) {
    this.setData({ wechatId: e.detail.value })
  },

  // 微博号输入
  onWeiboInput(e) {
    this.setData({ weiboId: e.detail.value })
  },

  // 保存伴侣
  onSave() {
    // 表单验证
    if (!this.data.name.trim()) {
      wx.showToast({ title: '请输入伴侣名称', icon: 'none' })
      return
    }
    if (!this.data.gender) {
      wx.showToast({ title: '请选择性别', icon: 'none' })
      return
    }

    this.setData({ isSubmitting: true })

    // 构建伴侣数据
    const partner = {
      id: Date.now().toString(),
      name: this.data.name.trim(),
      gender: this.data.gender,
      avatar: this.data.avatar,
      phone: this.data.phone.trim(),
      wechat_id: this.data.wechatId.trim(),
      weibo_id: this.data.weiboId.trim(),
      created_at: new Date().toISOString()
    }

    // 保存到本地存储
    const partners = wx.getStorageSync('partners') || []
    partners.push(partner)
    wx.setStorageSync('partners', partners)

    wx.showToast({
      title: '保存成功',
      icon: 'success'
    })

    setTimeout(() => {
      wx.navigateBack()
    }, 1500)
  },

  // 返回上一页
  onBack() {
    wx.navigateBack()
  }
})
