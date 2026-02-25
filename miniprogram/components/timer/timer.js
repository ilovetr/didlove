Component({
  properties: {
    visible: {
      type: Boolean,
      value: false
    }
  },

  data: {
    hours: 0,
    minutes: 0,
    seconds: 0,
    timeText: '00:00:00',
    isRunning: false,
    isPaused: false,
    showTypeSelect: false,
    timerId: null
  },

  lifetimes: {
    attached() {
      console.log('timer attached, visible:', this.properties.visible)
      // 组件挂载时，如果可见则启动计时器
      if (this.properties.visible) {
        // 使用 setTimeout 确保在 ready 之后执行，避免重复启动
        setTimeout(() => {
          if (!this.data.isRunning) {
            this.startTimer()
          }
        }, 0)
      }
    },
    ready() {
      console.log('timer ready, visible:', this.properties.visible)
      // ready 时不再启动，由 attached 或 observers 处理
    },
    detached() {
      // 组件卸载时停止计时器
      this.stopTimer()
    }
  },

  observers: {
    'visible': function(visible) {
      console.log('visible changed:', visible, 'isRunning:', this.data.isRunning, 'timerId:', this.data.timerId)
      if (visible) {
        // 延迟启动，避免与 attached 冲突
        setTimeout(() => {
          if (!this.data.isRunning) {
            console.log('starting timer from observer')
            this.startTimer()
          }
        }, 50)
      } else {
        console.log('stopping timer from observer')
        this.stopTimer()
      }
    }
  },

  methods: {
    // 阻止冒泡
    preventBubble() {
      // 什么都不做，只是阻止事件冒泡
    },

    // 开始计时
    startTimer() {
      // 先停止之前的计时器（如果有）
      this.stopTimer()
      
      this.setData({
        hours: 0,
        minutes: 0,
        seconds: 0,
        timeText: '00:00:00',
        isRunning: true,
        isPaused: false,
        showTypeSelect: false
      })

      const timerId = setInterval(() => {
        console.log('setInterval callback, isPaused:', this.data.isPaused)
        if (!this.data.isPaused) {
          this.updateTime()
        }
      }, 1000)
      
      // 使用 setData 保存 timerId，确保数据同步
      this.setData({
        timerId: timerId
      })
      console.log('timer started, timerId:', timerId)
    },

    // 停止计时
    stopTimer() {
      if (this.data.timerId) {
        clearInterval(this.data.timerId)
        this.setData({
          timerId: null
        })
        console.log('timer stopped')
      }
    },

    // 更新时间
    updateTime() {
      console.log('updateTime called')
      let { hours, minutes, seconds } = this.data

      seconds++
      if (seconds >= 60) {
        seconds = 0
        minutes++
        if (minutes >= 60) {
          minutes = 0
          hours++
        }
      }

      const timeText = this.formatTime(hours) + ':' + this.formatTime(minutes) + ':' + this.formatTime(seconds)
      console.log('updating time to:', hours, minutes, seconds, 'timeText:', timeText)
      this.setData({
        hours,
        minutes,
        seconds,
        timeText
      }, () => {
        console.log('setData completed, new seconds:', this.data.seconds)
      })
    },

    // 暂停/继续
    onPauseResume() {
      this.setData({
        isPaused: !this.data.isPaused
      })
    },

    // 结束计时
    onEnd() {
      this.stopTimer()
      this.setData({
        isRunning: false,
        showTypeSelect: true
      })
    },

    // 选择记录类型
    onSelectType(e) {
      const type = e.currentTarget.dataset.type
      // 计算时长（分钟），小于1分钟按1分钟计算
      let duration = this.data.hours * 60 + this.data.minutes
      if (duration < 1) {
        duration = 1
      }

      this.triggerEvent('selectType', {
        type,
        duration
      })

      this.onClose()
    },

    // 关闭弹窗
    onClose() {
      this.stopTimer()
      // 重置所有状态
      this.setData({
        isRunning: false,
        isPaused: false,
        hours: 0,
        minutes: 0,
        seconds: 0,
        timeText: '00:00:00'
      })
      this.triggerEvent('close')
    },

    // 格式化时间显示
    formatTime(value) {
      return String(value).padStart(2, '0')
    }
  }
})
