# TokenSubscribe Contract Test Suite

本测试套件为TokenSubscribe合约提供全面的测试覆盖。

## 测试结构

### 1. 部署测试 (Deployment)
- ✅ 验证合约初始化参数
- ✅ 验证兑换规则设置
- ✅ 验证无效参数时的回滚

### 2. EIP712签名助手测试 (EIP712 Signature Helpers)
- ✅ 域分隔符生成
- ✅ 类型化数据哈希生成

### 3. 许可验证测试 (Permit Validation)
- ✅ 有效许可验证
- ✅ 过期许可拒绝
- ✅ 错误签名拒绝

### 4. ETH申购测试 (ETH Subscription)
- ✅ 成功的ETH申购
- ✅ 支付金额不匹配时回滚
- ✅ 非基础单位倍数时回滚
- ✅ 错误申购者时回滚
- ✅ 重复使用nonce时回滚

### 5. 代币申购测试 (Token Subscription)
- ✅ 成功的ERC20代币申购
- ✅ 在代币函数中使用ETH地址时回滚
- ✅ 授权不足时回滚

### 6. 访问控制测试 (Access Control)
- ✅ 收款地址更新
- ✅ 非所有者访问拒绝
- ✅ 授权签名者更新
- ✅ 暂停和恢复功能

### 7. 兑换规则管理测试 (Exchange Rules Management)
- ✅ 更新兑换规则
- ✅ 空规则数组时回滚
- ✅ 重复支付代币时回滚

### 8. 查询函数测试 (View Functions)
- ✅ 申购数量计算
- ✅ 无效支付金额处理
- ✅ 兑换规则获取
- ✅ 不存在规则时回滚

### 9. 边界情况测试 (Edge Cases)
- ✅ 直接ETH转账拒绝
- ✅ 大金额处理
- ✅ 多用户场景

## 运行测试

```bash
# 安装依赖
npm install

# 运行所有测试
npx hardhat test

# 运行特定测试文件
npx hardhat test test/TokenSubscribe.test.ts

# 运行测试并显示详细输出
npx hardhat test --verbose

# 运行测试并显示Gas使用情况
REPORT_GAS=true npx hardhat test
```

## 测试覆盖率

```bash
# 生成覆盖率报告
npx hardhat coverage
```

## 主要测试场景

### 1. 签名验证流程
测试完整的EIP712签名生成、验证和使用流程，确保只有授权签名者的许可才能通过验证。

### 2. CEI模式验证
验证合约严格遵循检查-效果-交互模式，确保状态变更在外部调用前完成。

### 3. 重入攻击防护
通过ReentrancyGuard和正确的CEI模式实现，验证合约对重入攻击的防护。

### 4. 权限管理
测试所有者权限、角色管理和访问控制机制。

### 5. 业务逻辑
验证申购逻辑、兑换规则、统计计算等核心业务功能。

## 测试数据

- **ETH兑换规则**: 0.1 ETH → 100 目标代币
- **ERC20兑换规则**: 10 PAY → 50 目标代币
- **测试用户**: 6个账户（所有者、收款人、授权签名者、3个用户）
- **初始代币供应**: 1,000,000 代币

## 注意事项

1. 测试使用Hardhat本地网络
2. 每个测试用例都会重新部署合约
3. 签名使用标准EIP712格式
4. 所有金额使用18位小数精度