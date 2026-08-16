# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

主控在班次刚开始时切换到备控，会把现场刚录入的状态全部清空，请帮我修复。

系统启动后、第一次周期快照还没生成前，操作员已经登记了两个电池舱、设置了 150kW 负荷、创建了一张工单并切到离网状态。此时主控心跳丢失，备控能正常接管，但接管后电池舱数量变成 0，工单消失，电网状态和负荷都回到零值。已经保存过一次快照后再切换则能正常恢复。

期望：没有任何有效快照时，故障切换只提升备控，不应拿空快照覆盖当前内存状态；存在有效快照时仍按既有规则回放最近快照，并保留控制器自身的接管状态。修复后请保证 go test ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/goS-09
- 仓库地址：https://github.com/11DingKing/goS-09.git
- parent SHA：9e8af8d261597d4ce1f10943dfbc282d2de6d745

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/goS-09.git bug-repro
cd bug-repro
git checkout --detach 9e8af8d261597d4ce1f10943dfbc282d2de6d745
go test ./internal/app -run "^TestFailoverEarlyInTheShiftKeepsOperationalState$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/app -run "^TestFailoverEarlyInTheShiftKeepsOperationalState$" -count=1 -v
=== RUN   TestFailoverEarlyInTheShiftKeepsOperationalState
    failover_state_test.go:51: registered cabins after takeover = 0, want 2
    failover_state_test.go:55: work orders after takeover = 0, want 1
    failover_state_test.go:60: grid state after takeover = "", want "off_grid"
    failover_state_test.go:63: fleet demand after takeover = 0.0, want 150
--- FAIL: TestFailoverEarlyInTheShiftKeepsOperationalState (0.01s)
FAIL
FAIL	ejina-microgrid/internal/app	0.043s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/app -run "^TestFailoverEarlyInTheShiftKeepsOperationalState$" -count=1 -v
=== RUN   TestFailoverEarlyInTheShiftKeepsOperationalState
    failover_state_test.go:51: registered cabins after takeover = 0, want 2
    failover_state_test.go:55: work orders after takeover = 0, want 1
    failover_state_test.go:60: grid state after takeover = "", want "off_grid"
    failover_state_test.go:63: fleet demand after takeover = 0.0, want 150
--- FAIL: TestFailoverEarlyInTheShiftKeepsOperationalState (0.00s)
FAIL
FAIL	ejina-microgrid/internal/app	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./internal/app -run '^TestFailoverEarlyInTheShiftKeepsOperationalState$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./... 与 go vet ./... 通过
首个快照前故障切换保留舱、负荷、工单和离网状态；已有快照时仍回放最近快照；备控 ActiveID 与 FailoverCount 保持正确
