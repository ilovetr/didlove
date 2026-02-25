Component({
  data: {
    selected: 0,
    showAddMenu: false,
    showTimer: false,
    list: [
      {
        pagePath: "/pages/index/index",
        text: "首页"
      },
      {
        pagePath: "/pages/risk/risk",
        text: "风险"
      },
      {
        pagePath: "/pages/friends/friends",
        text: "好友"
      }
    ]
  },
  methods: {
    // 切换Tab
    switchTab(e) {
      const { index } = e.currentTarget.dataset
      const url = this.data.list[index].pagePath
      wx.switchTab({ url })
    },

    // 切换添加菜单显示/隐藏
    toggleAddMenu() {
      const { showAddMenu } = this.data
      this.setData({ showAddMenu: !showAddMenu })
    },

    // 隐藏添加菜单
    hideAddMenu() {
      this.setData({ showAddMenu: false })
    },

    // 阻止冒泡
    preventBubble() {
      // 什么都不做，只是阻止事件冒泡
    },

    // 添加爱爱记录
    addSexRecord() {
      this.hideAddMenu()
      wx.navigateTo({
        url: '/pages/records/add/add'
      })
    },

    // 添加自慰记录
    addMasturbationRecord() {
      this.hideAddMenu()
      wx.navigateTo({
        url: '/pages/records/add_masturbation/add_masturbation'
      })
    },

    // 打开计时器
    openTimer() {
      this.hideAddMenu()
      this.setData({ showTimer: true })
    },

    // 隐藏计时器
    hideTimer() {
      this.setData({ showTimer: false })
    },

    // 计时器关闭回调
    onTimerClose() {
      this.setData({ showTimer: false })
    },

    // 计时器选择类型回调
    onTimerSelectType(e) {
      const { type } = e.detail
      this.setData({ showTimer: false })

      if (type === 'sex') {
        wx.navigateTo({
          url: '/pages/records/add/add'
        })
      } else if (type === 'masturbation') {
        wx.navigateTo({
          url: '/pages/records/add_masturbation/add_masturbation'
        })
      }
    },

    // 添加经期记录
    addPeriodRecord() {
      this.hideAddMenu()
      wx.showToast({
        title: '经期功能开发中',
        icon: 'none'
      })
    }
  }
})
