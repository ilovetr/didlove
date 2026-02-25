/**
 * 微信小程序预览脚本
 * 使用 miniprogram-ci 进行预览
 */

const ci = require('miniprogram-ci')
const path = require('path')

// 项目配置
const projectConfig = {
  appid: 'wxc0120b0173d06293', // 替换为实际的小程序 AppID
  type: 'miniProgram',
  projectPath: __dirname,
  privateKeyPath: path.join(__dirname, 'private.key'), // 私钥文件路径
  ignores: ['node_modules/**/*', 'preview.js', 'private.key']
}

// 预览配置
const previewConfig = {
  desc: '爱了么小程序预览',
  setting: {
    es6: true,
    es7: true,
    minify: true,
    codeProtect: false,
    minifyJS: false,
    minifyWXML: false,
    minifyWXSS: false,
    autoPrefixWXSS: false
  },
  qrcodeFormat: 'terminal', // 在终端显示二维码
  qrcodeOutputDest: path.join(__dirname, 'preview-qrcode.png'), // 二维码保存路径
  pagePath: 'pages/index/index', // 预览页面路径
  searchQuery: '', // 启动参数
  scene: 1011 // 场景值
}

// 上传配置
const uploadConfig = {
  version: '1.0.0',
  desc: '爱了么小程序 v1.0.0',
  setting: {
    es6: true,
    es7: true,
    minify: true,
    codeProtect: true,
    minifyJS: true,
    minifyWXML: true,
    minifyWXSS: true,
    autoPrefixWXSS: true
  }
}

// 预览函数
async function preview() {
  try {
    console.log('🚀 开始生成预览版...')
    
    const project = new ci.Project(projectConfig)
    
    const result = await ci.preview({
      project,
      ...previewConfig
    })
    
    console.log('✅ 预览版生成成功！')
    console.log('📱 请使用微信扫描二维码预览小程序')
    
    if (result.qrcodeBuffer) {
      console.log('🖼️  二维码已保存到:', previewConfig.qrcodeOutputDest)
    }
    
    return result
  } catch (error) {
    console.error('❌ 预览版生成失败:', error.message)
    throw error
  }
}

// 上传函数
async function upload() {
  try {
    console.log('🚀 开始上传代码...')
    
    const project = new ci.Project(projectConfig)
    
    const result = await ci.upload({
      project,
      ...uploadConfig
    })
    
    console.log('✅ 代码上传成功！')
    console.log('📦 版本号:', uploadConfig.version)
    
    return result
  } catch (error) {
    console.error('❌ 代码上传失败:', error.message)
    throw error
  }
}

// 获取帮助信息
function showHelp() {
  console.log(`
爱了么小程序预览工具

使用方法:
  node preview.js [命令]

命令:
  preview   生成预览版二维码
  upload    上传代码到微信服务器
  help      显示帮助信息

示例:
  node preview.js preview    # 生成预览二维码
  node preview.js upload     # 上传代码
`)
}

// 主函数
async function main() {
  const command = process.argv[2]
  
  switch (command) {
    case 'preview':
      await preview()
      break
    case 'upload':
      await upload()
      break
    case 'help':
    default:
      showHelp()
      break
  }
}

// 执行主函数
main().catch(error => {
  console.error('程序执行出错:', error)
  process.exit(1)
})
