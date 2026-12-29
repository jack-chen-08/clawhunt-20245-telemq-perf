# Dockerfile · 20245 交付包复跑镜像（Go 1.22）
# 用法：docker build -t 20245-verify . && docker run --rm 20245-verify
FROM golang:1.22

ENV CGO_ENABLED=0 \
    GOFLAGS=-mod=mod \
    REPORT_DIR=/srv/out

WORKDIR /srv

# 本包只用 Go 标准库，无 go.sum / 无第三方模块，不需要提前拉依赖
COPY . .

# 验收器脚本 04_verifier/run_verifier.py 需要 python3（Debian 基础镜像默认无）
RUN apt-get update \
    && apt-get install -y --no-install-recommends python3 \
    && rm -rf /var/lib/apt/lists/*

# 判分产物一律写 /srv/out（/srv 本体对 runner 只读）
RUN mkdir -p /srv/out && chmod 777 /srv/out \
    && chmod -R a+rX /srv \
    && (useradd -m -u 10001 runner || true)

USER 10001

# 复跑入口：验收器把 verifier_test.go 注入目标工程临时拷贝后 go test
CMD ["sh", "-c", "cd 04_verifier && TARGET=../03_reference python3 run_verifier.py --json /srv/out/verifier_reference.json"]

# 提交前自检（未在本机实跑 docker，见 RUN_LOG.md「未在本机跑的项」）：
#   docker build -t 20245-verify . && docker run --rm 20245-verify     # 期望 exit 0，15 passed / 0 failed
#   docker run --rm 20245-verify sh -c 'touch /srv/x'                  # 预期 Permission denied（只读是设计）
#   docker run --rm -v $PWD/out:/srv/out 20245-verify                  # 取回判分报告
