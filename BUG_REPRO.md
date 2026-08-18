# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

客户端带 X-Request-ID 发送非法 JSON 时，响应头保留该编号，但 JSON 错误体里的 request_id 为空，日志与客户端错误无法按同一编号关联。请先不要修改代码，定位响应构造过程中编号丢失的位置并给出证据。

## 含 Bug 版本

- 仓库：vance1028/keystonefield-30
- 仓库地址：https://github.com/vance1028/keystonefield-30.git
- parent SHA：c3218ceccac1d046ab9c8ebf7f4e4881030bd309

## 复现步骤

```bash
git clone -- https://github.com/vance1028/keystonefield-30.git bug-repro
cd bug-repro
git checkout --detach c3218ceccac1d046ab9c8ebf7f4e4881030bd309
go test ./internal/httpapi -run "^TestErrorBodyPreservesRequestID$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/httpapi -run "^TestErrorBodyPreservesRequestID$" -count=1 -v
=== RUN   TestErrorBodyPreservesRequestID
    error_request_id_test.go:25: header="client-error-request" body=map[error:map[code:conflict message:invalid json: conflict request_id:]]
--- FAIL: TestErrorBodyPreservesRequestID (0.00s)
FAIL
FAIL	environment-sample-platform/internal/httpapi	0.002s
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
$ go test ./internal/httpapi -run "^TestErrorBodyPreservesRequestID$" -count=1 -v
=== RUN   TestErrorBodyPreservesRequestID
    error_request_id_test.go:25: header="client-error-request" body=map[error:map[code:conflict message:invalid json: conflict request_id:]]
--- FAIL: TestErrorBodyPreservesRequestID (0.02s)
FAIL
FAIL	environment-sample-platform/internal/httpapi	0.146s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

准确说明中间件已设置的编号为何没有传入错误 envelope，并证明响应头与响应体不一致。
结论必须包含具体 Go 文件、具体符号、错误行为及其导致题面症状的完整因果机制，并提供实际代码阅读或定向复现证据。
先不要修改代码；目标仓库必须保持零改动，不得用猜测、泛化描述或修复方案代替根因证据。
