Page({
  data: {},

  onLoad() {},

  onTimerClose() {
    wx.navigateBack()
  },

  onTimerSelectType(e) {
    const { type } = e.detail
    if (type === 'sex') {
      wx.navigateTo({
        url: '/pages/records/add/add'
      })
    } else if (type === 'masturbation') {
      wx.navigateTo({
        url: '/pages/records/add_masturbation/add_masturbation'
      })
    }
  }
})
