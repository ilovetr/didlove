const app = getApp()

Page({
  data: {
    partners: [],
    isLoading: false
  },

  onLoad() {
    this.loadPartners()
  },

  onShow() {
    if (app.globalData.token) {
      this.loadPartners()
    }
  },

  // 加载伴侣列表（从本地存储读取）
  loadPartners() {
    this.setData({ isLoading: true })

    // 从本地存储读取伴侣列表
    const partners = wx.getStorageSync('partners') || []
    this.setData({
      partners: partners,
      isLoading: false
    })
    wx.stopPullDownRefresh()
  },

  // 添加伴侣
  addPartner() {
    wx.navigateTo({
      url: '/pages/partners/add/add'
    })
  },

  // 查看伴侣详情
  viewPartner(e) {
    const id = e.currentTarget.dataset.id
    wx.navigateTo({
      url: `/pages/partners/detail?id=${id}`
    })
  },

  // 编辑伴侣
  editPartner(e) {
    const id = e.currentTarget.dataset.id
    wx.navigateTo({
      url: `/pages/partners/edit?id=${id}`
    })
  },

  // 删除伴侣
  deletePartner(e) {
    const id = e.currentTarget.dataset.id
    const name = e.currentTarget.dataset.name

    wx.showModal({
      title: '确认删除',
      content: `确定要删除伴侣 "${name}" 吗？\n删除后将无法恢复`,
      confirmColor: '#FF6B9D',
      success: (res) => {
        if (res.confirm) {
          this.doDeletePartner(id)
        }
      }
    })
  },

  // 执行删除（从本地存储删除）
  doDeletePartner(id) {
    wx.showLoading({ title: '删除中...' })

    // 从本地存储删除伴侣
    let partners = wx.getStorageSync('partners') || []
    partners = partners.filter(p => p.id !== id)
    wx.setStorageSync('partners', partners)

    wx.hideLoading()
    wx.showToast({
      title: '删除成功',
      icon: 'success'
    })
    this.loadPartners()
  },

  // 下拉刷新
  onPullDownRefresh() {
    this.loadPartners()
  }
})
