#!/bin/bash

# 仓库同步脚本
# 用于管理主仓库(CNB)和备用仓库(GitHub)之间的代码同步

# 远程仓库名称
ORIGIN_REMOTE="origin"      # 主仓库 (CNB)
BACKUP_REMOTE="backup"      # 备用仓库 (GitHub)

# 分支名称（可根据需要修改）
BRANCH="master"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 打印成功消息
info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

# 打印警告消息
warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# 打印错误消息
error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查是否在 git 仓库中
check_git_repo() {
    if ! git rev-parse --is-inside-work-tree &>/dev/null; then
        error "当前目录不是 git 仓库"
        exit 1
    fi
}

# 检查远程仓库是否存在
check_remote_exists() {
    local remote_name=$1
    if ! git remote get-url "$remote_name" &>/dev/null; then
        error "远程仓库 '$remote_name' 不存在，请先添加"
        exit 1
    fi
}

# 推送到单个仓库
push_to_remote() {
    local remote_name=$1
    local branch=$2
    
    info "推送到 $remote_name..."
    if git push "$remote_name" "$branch"; then
        info "成功推送到 $remote_name"
        return 0
    else
        error "推送 $remote_name 失败"
        return 1
    fi
}

# 从远程仓库拉取
pull_from_remote() {
    local remote_name=$1
    local branch=$2
    
    info "从 $remote_name 拉取..."
    if git pull "$remote_name" "$branch"; then
        info "成功从 $remote_name 拉取"
        return 0
    else
        error "拉取 $remote_name 失败"
        return 1
    fi
}

# 显示帮助信息
show_help() {
    echo "仓库同步脚本"
    echo ""
    echo "用法: $0 <命令>"
    echo ""
    echo "命令:"
    echo "  backup-push   将代码推送到备用仓库 (GitHub)"
    echo "  backup-pull   从备用仓库拉取代码"
    echo "  sync-push     推送到两个仓库（主仓库 + 备用仓库）"
    echo "  sync-pull     从备用仓库拉取并推送到主仓库（用于同步 Dependabot 合并的更新）"
    echo "  status        显示远程仓库状态"
    echo "  help          显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 backup-push   # 推送到 GitHub"
    echo "  $0 sync-pull     # 从 GitHub 拉取 Dependabot 更新并推送到 CNB"
}

# 显示状态
show_status() {
    info "当前远程仓库配置:"
    echo ""
    git remote -v
    echo ""
    info "当前分支: $(git rev-parse --abbrev-ref HEAD)"
    info "当前提交: $(git rev-parse --short HEAD)"
}

# 主函数
main() {
    local command=$1
    
    case "$command" in
        backup-push)
            check_git_repo
            check_remote_exists "$BACKUP_REMOTE"
            push_to_remote "$BACKUP_REMOTE" "$BRANCH"
            ;;
        
        backup-pull)
            check_git_repo
            check_remote_exists "$BACKUP_REMOTE"
            pull_from_remote "$BACKUP_REMOTE" "$BRANCH"
            ;;
        
        sync-push)
            check_git_repo
            check_remote_exists "$ORIGIN_REMOTE"
            check_remote_exists "$BACKUP_REMOTE"
            
            info "=== 开始同步推送 ==="
            
            # 先推送到主仓库
            if push_to_remote "$ORIGIN_REMOTE" "$BRANCH"; then
                # 再推送到备用仓库
                push_to_remote "$BACKUP_REMOTE" "$BRANCH"
                info "=== 同步推送完成 ==="
            fi
            ;;
        
        sync-pull)
            check_git_repo
            check_remote_exists "$ORIGIN_REMOTE"
            check_remote_exists "$BACKUP_REMOTE"
            
            info "=== 开始同步拉取（用于 Dependabot 更新） ==="
            info "此操作会从 GitHub 拉取更新，然后推送到 CNB"
            
            # 从备用仓库拉取
            if pull_from_remote "$BACKUP_REMOTE" "$BRANCH"; then
                # 推送到主仓库
                info "将更新推送到主仓库..."
                if push_to_remote "$ORIGIN_REMOTE" "$BRANCH"; then
                    info "=== 同步拉取完成 ==="
                fi
            fi
            ;;
        
        status)
            check_git_repo
            show_status
            ;;
        
        help)
            show_help
            ;;
        
        *)
            error "未知命令: $command"
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"