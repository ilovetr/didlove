# 爱了么小程序预览工具

## 安装

```bash
npm install
```

## 配置

1. 在 `preview.js` 中修改 `appid` 为您的小程序 AppID
2. 将微信小程序的私钥文件 `private.key` 放在项目根目录

## 使用方法

### 生成预览二维码

```bash
node preview.js preview
```

执行后会生成预览二维码，使用微信扫码即可预览小程序。

### 上传代码

```bash
node preview.js upload
```

将代码上传到微信小程序后台。

### 显示帮助

```bash
node preview.js help
```

## 获取私钥

1. 登录[微信公众平台](https://mp.weixin.qq.com/)
2. 进入小程序后台 → 开发 → 开发设置
3. 找到「小程序代码上传」部分
4. 下载私钥文件（.key格式）
5. 将私钥文件重命名为 `private.key` 并放在项目根目录

## 注意事项

- 私钥文件非常重要，请勿泄露
- 建议将 `private.key` 添加到 `.gitignore`
- 预览版有效期为 25 分钟
