# VoiceKey

通过声纹特征生成唯一密码的命令行工具。利用人声中随年龄相对稳定的声学特征（MFCC 共振峰），结合 PBKDF2 密钥派生算法，从语音中生成可复现的高强度密码。

## 原理

### 为什么声音可以作为密码来源？

人的声道几何结构（声道长度、形状、共振腔）在成年后基本固定，这些解剖学特征决定了声音的 **共振峰频率 (Formants)** 分布。虽然音调、音量会随年龄变化，但以下特征高度稳定：

| 特征 | 说明 | 稳定性 |
|------|------|--------|
| 声道几何形状 | 声道长度、形状等解剖结构 | 成年后基本固定 |
| 共振峰频率 (F1/F2/F3) | 声道共振频率分布 | 高度稳定 |
| 频谱包络 | 声音能量的频率分布模式 | 稳定 |
| MFCC | 模拟人耳感知的频谱特征 | 工业标准 |

### 处理流程

```
音频输入 (WAV/麦克风)
    │
    ▼
预加重 (Pre-emphasis α=0.97)
    │
    ▼
分帧加窗 (512 样本帧, Hamming 窗)
    │
    ▼
FFT → 功率谱
    │
    ▼
Mel 滤波器组 (26 个三角滤波器)
    │
    ▼
DCT → MFCC (13 系数)
    │
    ▼
聚合 (均值 + 标准差 + 一阶差分 = 39 维特征向量)
    │
    ▼
量化模糊保险箱 (256 bins, 容错匹配)
    │
    ▼
PBKDF2 密钥派生 (SHA-256/384/512, 可配置迭代次数)
    │
    ▼
密码 / Hex 密钥 / 助记词短语
```

### 容错机制

同一人多次录音的 MFCC 特征会有微小差异。系统使用 **量化模糊保险箱 (Fuzzy Vault)** 将连续特征离散化为 256 个桶，允许 ±1 桶的误差，确保同一人的不同录音能生成相同密码。

## 安装

### 依赖

- Go 1.25+
- CGO 支持 (malgo 需要)
- Windows: 无需额外依赖
- Linux: `libasound2-dev` (ALSA)
- macOS: 系统自带 CoreAudio

### 构建

```bash
git clone <repo>
cd gotask
go build -o voicekey ./cmd/voicekey
```

## 使用

### 基本用法

```bash
# 从 WAV 文件生成密码
voicekey -i voice.wav

# 从麦克风实时录音
voicekey -live

# 录音 10 秒
voicekey -live -d 10
```

### 输出格式

```bash
# 生成 32 位密码 (默认)
voicekey -i voice.wav -t password -l 32

# 生成 256 位 hex 密钥
voicekey -i voice.wav -t hex -l 64

# 生成 12 词助记词短语
voicekey -i voice.wav -t passphrase -l 12
```

### 安全参数

```bash
# SHA-256, 100000 次迭代 (默认)
voicekey -i voice.wav

# SHA-384, 200000 次迭代
voicekey -i voice.wav -sha 384 -iter 200000

# SHA-512, 500000 次迭代
voicekey -i voice.wav -sha 512 -iter 500000

# 自定义 salt
voicekey -i voice.wav -s "my-custom-salt"
```

### 完整参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `-i` | 输入 WAV 文件 | - |
| `-live` | 从麦克风录音 | false |
| `-d` | 录音时长 (秒) | 5 |
| `-t` | 输出类型: password/hex/passphrase | password |
| `-l` | 密码长度/词数 | 32 |
| `-s` | 自定义 salt | - |
| `-iter` | PBKDF2 迭代次数 | 100000 |
| `-sha` | SHA 位数: 256/384/512 | 256 |

## 项目结构

```
├── cmd/
│   └── voicekey/main.go      # CLI 入口
├── internal/
│   ├── audio/
│   │   ├── wav.go            # WAV 解析 + 预加重
│   │   └── record.go         # 麦克风录音 (malgo)
│   ├── features/
│   │   └── mfcc.go           # MFCC 特征提取 (FFT, Mel, DCT)
│   ├── fuzzy/
│   │   └── vault.go          # 模糊保险箱容错
│   └── crypto/
│       └── generator.go      # PBKDF2 密码派生
├── go.mod
└── README.md
```

## 安全建议

1. **迭代次数**: 生产环境建议 ≥ 200,000 次
2. **Salt**: 使用固定 salt 确保同一声音始终生成相同密码；更换 salt 会改变输出
3. **SHA 选择**: SHA-512 提供更高安全边际，但计算成本略高
4. **录音质量**: 安静环境、固定距离麦克风、正常语速朗读 3-5 秒
5. **备份**: 记录你的 salt 和参数设置，否则无法复现密码

## 局限性

- 需要 WAV 格式输入 (16-bit PCM)
- 重病或声带手术可能改变声纹特征
- 儿童变声期前特征不稳定
- 不提供加密存储，仅做密码派生

## License

MIT
